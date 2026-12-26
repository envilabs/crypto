//! One key into many: HKDF-SHA-256.

use hkdf::Hkdf;
use sha2::Sha256;
use zeroize::Zeroizing;

use crate::{Error, require_non_empty};

/// Makes a 32-byte key for one purpose, such as `myapp/files/v1`. Another purpose gives an unrelated key. The
/// secret must already be hard to guess: a random key or token. For a password use
/// [`key_from_password`](crate::key_from_password).
pub fn derive_key(secret: &[u8], purpose: &str) -> Result<Zeroizing<[u8; 32]>, Error> {
    if secret.len() < 16 {
        return Err(Error::Invalid("secret must be at least 16 bytes".into()));
    }
    require_non_empty(purpose, "purpose")?;
    Ok(hkdf_sha256(secret, None, purpose.as_bytes()))
}

pub(crate) fn hkdf_sha256(secret: &[u8], salt: Option<&[u8]>, purpose: &[u8]) -> Zeroizing<[u8; 32]> {
    let mut key = Zeroizing::new([0; 32]);
    Hkdf::<Sha256>::new(salt, secret)
        .expand(purpose, &mut *key)
        .expect("HKDF-SHA-256 can always make 32 bytes");
    key
}
