//! The shared vectors, and boxes that must not open.

use envi_crypto::*;
use serde_json::Value;
use x_wing::{DecapsulationKeyRejectNonContrib, TryDecapsulate};

fn vectors() -> Value {
    serde_json::from_str(include_str!("../../vectors/v1.json")).unwrap()
}

fn each<'a>(vectors: &'a Value, group: &str) -> &'a [Value] {
    let list = vectors[group].as_array().unwrap();
    assert!(!list.is_empty(), "{group} is missing");
    list
}

fn hex_field(vector: &Value, name: &str) -> Vec<u8> {
    hex::decode(text_field(vector, name)).unwrap()
}

fn text_field<'a>(vector: &'a Value, name: &str) -> &'a str {
    vector[name].as_str().unwrap()
}

fn flip(original: &[u8], index: usize) -> Vec<u8> {
    let mut flipped = original.to_vec();
    flipped[index] ^= 1;
    flipped
}

#[test]
fn shared_vectors() {
    let all = vectors();
    for vector in each(&all, "xwing") {
        let private_key = hex_field(vector, "privateKey");
        assert_eq!(public_key_of(&private_key).unwrap(), hex_field(vector, "publicKey"));
        let key = DecapsulationKeyRejectNonContrib::from(<[u8; 32]>::try_from(private_key).unwrap());
        let shared = key
            .try_decapsulate(&hex_field(vector, "ciphertext")[..].try_into().unwrap())
            .unwrap();
        assert_eq!(shared[..], hex_field(vector, "sharedSecret"));
    }
    for vector in each(&all, "derive") {
        assert_eq!(
            derive_key(&hex_field(vector, "secret"), text_field(vector, "purpose")).unwrap()[..],
            hex_field(vector, "key")
        );
    }
    for vector in each(&all, "password") {
        let number = |name: &str| vector["cost"][name].as_u64().unwrap() as u32;
        let cost = Cost {
            memory: number("memory"),
            passes: number("passes"),
            parallelism: number("parallelism"),
        };
        assert_eq!(
            key_from_password(text_field(vector, "password"), &hex_field(vector, "salt"), cost).unwrap()[..],
            hex_field(vector, "key")
        );
    }
    for vector in each(&all, "encrypt") {
        assert_eq!(
            *decrypt(
                &hex_field(vector, "key"),
                &hex_field(vector, "box"),
                text_field(vector, "context")
            )
            .unwrap(),
            hex_field(vector, "plaintext")
        );
    }
    for vector in each(&all, "seal") {
        assert_eq!(
            *open(
                &hex_field(vector, "privateKey"),
                &hex_field(vector, "box"),
                text_field(vector, "context")
            )
            .unwrap(),
            hex_field(vector, "plaintext")
        );
    }
    for vector in each(&all, "badPublicKeys") {
        let refused = seal(&hex_field(vector, "publicKey"), b"x", "c").unwrap_err();
        assert_eq!(
            refused.to_string(),
            "public key isn't valid",
            "{}",
            text_field(vector, "why")
        );
    }
    for vector in each(&all, "badBoxes") {
        assert_eq!(
            open(
                &hex_field(vector, "privateKey"),
                &hex_field(vector, "box"),
                text_field(vector, "context")
            ),
            Err(Error::CannotOpen)
        );
    }
}

#[test]
fn a_changed_box_never_opens() {
    let key = new_key().unwrap();
    let sealed = encrypt(&key[..], b"hello", "c").unwrap();
    assert_eq!(*decrypt(&key[..], &sealed, "c").unwrap(), b"hello");
    for index in 0..sealed.len() {
        assert_eq!(decrypt(&key[..], &flip(&sealed, index), "c"), Err(Error::CannotOpen));
        assert_eq!(decrypt(&key[..], &sealed[..index], "c"), Err(Error::CannotOpen));
    }
    assert_eq!(decrypt(&new_key().unwrap()[..], &sealed, "c"), Err(Error::CannotOpen));
    assert_eq!(decrypt(&key[..], &sealed, "d"), Err(Error::CannotOpen));

    let (private_key, public_key) = new_key_pair().unwrap();
    let sealed = seal(&public_key, b"hello", "c").unwrap();
    assert_eq!(*open(&private_key[..], &sealed, "c").unwrap(), b"hello");
    // One byte in the header, the ML-KEM half, the X25519 half, the nonce, the ciphertext and the tag.
    for index in [0, 8, 1095, 1096, 1127, 1128, 1140, sealed.len() - 1] {
        assert_eq!(
            open(&private_key[..], &flip(&sealed, index), "c"),
            Err(Error::CannotOpen)
        );
        assert_eq!(open(&private_key[..], &sealed[..index], "c"), Err(Error::CannotOpen));
    }
    assert_eq!(
        open(&new_key_pair().unwrap().0[..], &sealed, "c"),
        Err(Error::CannotOpen)
    );
    assert_eq!(open(&private_key[..], &sealed, "d"), Err(Error::CannotOpen));
}

#[test]
fn wrong_arguments_are_refused() {
    let (private_key, public_key) = new_key_pair().unwrap();
    let key = new_key().unwrap();
    let salt = new_salt().unwrap();
    let cost = Cost::default();
    for (want, got) in [
        ("context must not be empty", encrypt(&key[..], b"", "").err()),
        ("key must be 32 bytes, got 16", encrypt(&key[..16], b"", "c").err()),
        ("context must not be empty", seal(&public_key, b"", "").err()),
        (
            "public key must be 1216 bytes, got 1215",
            seal(&public_key[1..], b"", "c").err(),
        ),
        (
            "private key must be 32 bytes, got 31",
            open(&private_key[1..], b"", "c").err(),
        ),
        ("secret must be at least 16 bytes", derive_key(b"too short", "p").err()),
        ("purpose must not be empty", derive_key(&key[..], "").err()),
        ("password must not be empty", key_from_password("", &salt, cost).err()),
        (
            "salt must be 16 bytes, got 8",
            key_from_password("p", &salt[..8], cost).err(),
        ),
        (
            "memory must be from 65536 to 1048576",
            key_from_password("p", &salt, Cost { memory: 1024, ..cost }).err(),
        ),
        (
            "passes must be from 3 to 10",
            key_from_password("p", &salt, Cost { passes: 11, ..cost }).err(),
        ),
        (
            "parallelism must be from 1 to 4",
            key_from_password("p", &salt, Cost { parallelism: 0, ..cost }).err(),
        ),
    ] {
        assert_eq!(got.map(|error| error.to_string()).as_deref(), Some(want));
    }
}
