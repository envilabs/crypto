//! Encrypt with one shared key: AES-256-GCM.
//! A box is: nonce (12 bytes), ciphertext, tag (16 bytes).

use aes_gcm::{
    Aes256Gcm, KeyInit,
    aead::{Aead, Payload},
};
use zeroize::Zeroizing;

use crate::{Error, exact_bytes, random_bytes, require_non_empty};

const NONCE: usize = 12;
const TAG: usize = 16;

/// Makes a random key for [`encrypt`].
pub fn new_key() -> Result<Zeroizing<[u8; 32]>, Error> {
    Ok(Zeroizing::new(random_bytes()?))
}

/// Locks plaintext. The context says what the box is for, such as `notes|user-7|note-12`. It is not secret and
/// not stored in the box. The same context is needed to open it, so a box can't be moved elsewhere.
pub fn encrypt(key: &[u8], plaintext: &[u8], context: &str) -> Result<Vec<u8>, Error> {
    let aes = cipher(key, context)?;
    let nonce: [u8; NONCE] = random_bytes()?;
    let payload = Payload {
        msg: plaintext,
        aad: context.as_bytes(),
    };
    let sealed = aes
        .encrypt(&nonce.into(), payload)
        .map_err(|_| Error::Invalid("plaintext is too long".into()))?;
    Ok([&nonce[..], &sealed].concat())
}

/// Opens a box made by [`encrypt`].
pub fn decrypt(key: &[u8], sealed: &[u8], context: &str) -> Result<Zeroizing<Vec<u8>>, Error> {
    let aes = cipher(key, context)?;
    if sealed.len() < NONCE + TAG {
        return Err(Error::CannotOpen);
    }
    let (nonce, rest) = sealed.split_first_chunk::<NONCE>().ok_or(Error::CannotOpen)?;
    let payload = Payload {
        msg: rest,
        aad: context.as_bytes(),
    };
    let plaintext = aes.decrypt(&(*nonce).into(), payload).map_err(|_| Error::CannotOpen)?;
    Ok(Zeroizing::new(plaintext))
}

fn cipher(key: &[u8], context: &str) -> Result<Aes256Gcm, Error> {
    require_non_empty(context, "context")?;
    let key: &[u8; 32] = exact_bytes(key, "key")?;
    Ok(Aes256Gcm::new(key.into()))
}
