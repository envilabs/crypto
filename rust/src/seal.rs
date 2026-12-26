//! Encrypt to someone's public key, so only their private key opens it: X-Wing, then AES-256-GCM.
//! X-Wing is X25519 and ML-KEM-768 together. An attacker has to break both.
//! A sealed box is: header (8 bytes), X-Wing ciphertext (1120 bytes), then a box from `encrypt`.

use x_wing::{
    Ciphertext, DecapsulationKeyRejectNonContrib, Decapsulator, ENCAPSULATION_RANDOMNESS_SIZE, EncapsulationKey,
    KeyExport, TryDecapsulate,
};
use x25519_dalek::{PublicKey, StaticSecret};
use zeroize::Zeroizing;

use crate::{Error, decrypt, derive::hkdf_sha256, encrypt, exact_bytes, random_bytes, require_non_empty};

const PUBLIC_KEY_LEN: usize = 1216;
const CIPHERTEXT_LEN: usize = 1120;
const HEADER: &[u8; 8] = b"envi-xw1";
const PURPOSE: &[u8] = b"envi/seal/v2";

/// Makes a 32-byte private key and its 1216-byte public key.
pub fn new_key_pair() -> Result<(Zeroizing<[u8; 32]>, Vec<u8>), Error> {
    let private_key = Zeroizing::new(random_bytes()?);
    let public_key = public_key_of(&*private_key)?;
    Ok((private_key, public_key))
}

/// Returns the public half of a private key.
pub fn public_key_of(private_key: &[u8]) -> Result<Vec<u8>, Error> {
    Ok(decapsulation_key(private_key)?.encapsulation_key().to_bytes().to_vec())
}

/// Doesn't say who sent the box: anyone with the public key can make one.
pub fn seal(public_key: &[u8], plaintext: &[u8], context: &str) -> Result<Vec<u8>, Error> {
    let recipient_public_key: &[u8; PUBLIC_KEY_LEN] = exact_bytes(public_key, "public key")?;
    let invalid_public_key = || Error::Invalid("public key isn't valid".into());
    let encapsulation_key = EncapsulationKey::try_from(&recipient_public_key[..]).map_err(|_| invalid_public_key())?;
    if !x25519_half_is_contributory(recipient_public_key) {
        return Err(invalid_public_key());
    }
    let encapsulation_randomness = Zeroizing::new(random_bytes::<ENCAPSULATION_RANDOMNESS_SIZE>()?);
    let (ciphertext, shared_secret) = encapsulation_key.encapsulate_deterministic(&(*encapsulation_randomness).into());
    let sealed = encrypt(
        &*box_key(&shared_secret, &ciphertext, recipient_public_key),
        plaintext,
        context,
    )?;
    Ok([&HEADER[..], &ciphertext, &sealed].concat())
}

/// Opens a box made by [`seal`].
pub fn open(private_key: &[u8], sealed: &[u8], context: &str) -> Result<Zeroizing<Vec<u8>>, Error> {
    let private_key = decapsulation_key(private_key)?;
    require_non_empty(context, "context")?;
    let rest = sealed.strip_prefix(HEADER).ok_or(Error::CannotOpen)?;
    let (ciphertext, rest) = rest.split_at_checked(CIPHERTEXT_LEN).ok_or(Error::CannotOpen)?;
    let parsed_ciphertext = Ciphertext::try_from(ciphertext).map_err(|_| Error::CannotOpen)?;
    let shared_secret = private_key
        .try_decapsulate(&parsed_ciphertext)
        .map_err(|_| Error::CannotOpen)?;
    let public_key = private_key.encapsulation_key().to_bytes();
    decrypt(&*box_key(&shared_secret, ciphertext, &public_key), rest, context)
}

fn decapsulation_key(private_key: &[u8]) -> Result<DecapsulationKeyRejectNonContrib, Error> {
    let private_key: &[u8; 32] = exact_bytes(private_key, "private key")?;
    Ok((*private_key).into())
}

// A few X25519 public keys give everyone the same secret: zero. Go and TypeScript refuse them, so this does too.
fn x25519_half_is_contributory(public_key: &[u8; PUBLIC_KEY_LEN]) -> bool {
    let x25519_public_key = public_key
        .last_chunk::<32>()
        .expect("a public key is longer than 32 bytes");
    StaticSecret::from([1; 32])
        .diffie_hellman(&PublicKey::from(*x25519_public_key))
        .was_contributory()
}

// The key depends on everything that was exchanged, not only on the shared secret.
fn box_key(shared_secret: &[u8], ciphertext: &[u8], public_key: &[u8]) -> Zeroizing<[u8; 32]> {
    hkdf_sha256(shared_secret, Some(&[ciphertext, public_key].concat()), PURPOSE)
}
