# ADR-0030 — The archives are encrypted and sent by Amer itself, without a library

Status: Accepted

## Context

ADR-0029 sends each archive to an S3 storage, encrypted. The usual clients of S3 bring tens of dependencies for
four operations: send by parts, read, list, remove. The format of an encrypted archive must stay readable for years,
on a blank machine, by the binary alone.

## Decision

The four operations are written over the standard library, requests signed as version 4 of the AWS signature says.

An encrypted archive is the zip cut in pieces of 64 KiB, each sealed with AES-256-GCM, its place and whether it is the last being part of
what is sealed. The key of an archive is derived by HKDF-SHA256 from the key of the settings and a random salt, written at its head after a
mark and a format number.

## Consequences

- No outside dependency, nothing to submit nor to follow (ADR-0005, ADR-0011).
- Archives are sent as they are read, without a second copy on the disk, in parts of 16 MiB: 160 GB at most each.
- An archive changed, cut short or put together from two is refused when read.
- The format is versioned: another one is added beside it, the former staying readable.
- Amer handles what a client library would: a request tried again, an error read from the answer. The rest of S3 is not covered.
