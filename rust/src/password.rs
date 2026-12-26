//! A password into a key: Argon2id. Slow and memory-hungry on purpose, so guessing is expensive.

use argon2::{Algorithm, Argon2, Params, Version};
use unicode_normalization::UnicodeNormalization;
use zeroize::Zeroizing;

use crate::{Error, exact_bytes, random_bytes, require_non_empty};

/// How expensive a guess is.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct Cost {
    /// In KiB.
    pub memory: u32,
    /// How many times the memory is worked through.
    pub passes: u32,
    /// How many lanes.
    pub parallelism: u32,
}

impl Default for Cost {
    /// Also the lowest cost accepted, so a server can't ask a client for something weaker.
    fn default() -> Self {
        Self {
            memory: 64 * 1024,
            passes: 3,
            parallelism: 1,
        }
    }
}

// The highest, so a server can't make a client hang.
const MAX_COST: Cost = Cost {
    memory: 1024 * 1024,
    passes: 10,
    parallelism: 4,
};

/// Makes a salt. Store it beside the account: it isn't secret, but each password needs its own.
pub fn new_salt() -> Result<[u8; 16], Error> {
    random_bytes()
}

/// Turns a password into a 32-byte key. The password is normalised to NFC first, so `é` gives the same key on
/// every keyboard. Store the salt and the cost: both are needed to make the key again.
pub fn key_from_password(password: &str, salt: &[u8], cost: Cost) -> Result<Zeroizing<[u8; 32]>, Error> {
    require_non_empty(password, "password")?;
    let salt: &[u8; 16] = exact_bytes(salt, "salt")?;
    let minimum = Cost::default();
    for (name, value, lowest, highest) in [
        ("memory", cost.memory, minimum.memory, MAX_COST.memory),
        ("passes", cost.passes, minimum.passes, MAX_COST.passes),
        (
            "parallelism",
            cost.parallelism,
            minimum.parallelism,
            MAX_COST.parallelism,
        ),
    ] {
        if !(lowest..=highest).contains(&value) {
            return Err(Error::Invalid(format!("{name} must be from {lowest} to {highest}")));
        }
    }
    let password = Zeroizing::new(password.nfc().collect::<String>());
    let params = Params::new(cost.memory, cost.passes, cost.parallelism, Some(32)).map_err(argon2_error)?;
    let mut key = Zeroizing::new([0; 32]);
    Argon2::new(Algorithm::Argon2id, Version::V0x13, params)
        .hash_password_into(password.as_bytes(), salt, &mut *key)
        .map_err(argon2_error)?;
    Ok(key)
}

fn argon2_error(error: argon2::Error) -> Error {
    Error::Invalid(error.to_string())
}
