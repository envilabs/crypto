//! Post-quantum encryption that is hard to misuse.
//!
//! It writes the same bytes as the TypeScript and Go packages beside it. The format is in `spec/FORMAT.md`.
//!
//! ```
//! let (private_key, public_key) = envi_crypto::new_key_pair()?;
//! let sealed = envi_crypto::seal(&public_key, b"hello", "myapp|greeting")?;
//! assert_eq!(*envi_crypto::open(&private_key[..], &sealed, "myapp|greeting")?, b"hello");
//! # Ok::<(), envi_crypto::Error>(())
//! ```

mod derive;
mod encrypt;
mod password;
mod seal;

use std::fmt;

pub use derive::derive_key;
pub use encrypt::{decrypt, encrypt, new_key};
pub use password::{Cost, key_from_password, new_salt};
pub use seal::{new_key_pair, open, public_key_of, seal};
pub use zeroize::Zeroizing;

/// Why something failed.
#[derive(Clone, Debug, Eq, PartialEq)]
#[non_exhaustive]
pub enum Error {
    /// The one error for a wrong key, a wrong context and a changed box.
    CannotOpen,
    /// An argument had the wrong length or value.
    Invalid(String),
    /// The system gave no random bytes.
    NoRandomness,
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::CannotOpen => f.write_str("can't open: wrong key, wrong context, or the box was changed"),
            Self::Invalid(why) => f.write_str(why),
            Self::NoRandomness => f.write_str("the system gave no random bytes"),
        }
    }
}

impl std::error::Error for Error {}

fn random_bytes<const N: usize>() -> Result<[u8; N], Error> {
    let mut bytes = [0; N];
    getrandom::fill(&mut bytes).map_err(|_| Error::NoRandomness)?;
    Ok(bytes)
}

fn require_non_empty(text: &str, name: &str) -> Result<(), Error> {
    if text.is_empty() {
        return Err(Error::Invalid(format!("{name} must not be empty")));
    }
    Ok(())
}

fn exact_bytes<'a, const N: usize>(bytes: &'a [u8], name: &str) -> Result<&'a [u8; N], Error> {
    bytes
        .try_into()
        .map_err(|_| Error::Invalid(format!("{name} must be {N} bytes, got {}", bytes.len())))
}
