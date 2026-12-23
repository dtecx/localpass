"""Prints the contents of a LocalPass vault without using LocalPass.

The program is written in Go. This script opens the same file with other
implementations of the algorithms (argon2-cffi and PyNaCl), so it proves two
things: that the encryption is the standard one, and that the data can be
recovered even if LocalPass itself is no longer available.

    pip install argon2-cffi pynacl
    python tools/open_vault.py path/to/vault.db
"""

import getpass
import json
import sqlite3
import sys

from argon2.low_level import Type, hash_secret_raw
from nacl.bindings import crypto_aead_xchacha20poly1305_ietf_decrypt as decrypt

NONCE_SIZE = 24


def unseal(key, sealed, label):
    return decrypt(sealed[NONCE_SIZE:], label.encode(), sealed[:NONCE_SIZE], key)


def entries(path, master_password):
    db = sqlite3.connect(f"file:{path}?mode=ro", uri=True)
    time, memory, threads, salt, sealed_key = db.execute(
        "SELECT kdf_time, kdf_memory_kib, kdf_threads, salt, sealed_key FROM vault"
    ).fetchone()
    master_key = hash_secret_raw(master_password.encode(), salt, time, memory, threads, 32, Type.ID)
    vault_key = unseal(master_key, sealed_key, "localpass/v1/vault-key")
    for entry_id, sealed in db.execute("SELECT id, sealed FROM entries"):
        try:
            yield json.loads(unseal(vault_key, sealed, f"localpass/v1/entry/{entry_id}"))
        except Exception:
            yield {"id": entry_id, "damaged": True}


if __name__ == "__main__":
    for entry in entries(sys.argv[1], getpass.getpass("Master password: ")):
        print(json.dumps(entry, ensure_ascii=False, indent=2))
