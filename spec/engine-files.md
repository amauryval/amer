# Engine: the files — Specification

A part of `engine.md`, whose rules hold here.

## §8 Files — step 4

### §8.1 A file and the fields that hold it

A file is a record of the engine's, in the table `_files` (ADR-0028), and its content is on the disk. A field of a table points at it:

| Type    | Holds                                      | Behaves as               |
| ------- | ------------------------------------------ | ------------------------ |
| `file`  | one file, or none                          | a `relation` to a file   |
| `files` | an ordered list of files, each once        | a `relations` to files   |

- Such a field takes one constraint more, `accept`: the kinds of files it takes, as `image/*` or `application/pdf`. Another
  kind is refused with the code `accept`. It has no `on_delete`: a file that a record holds is not deleted (`referenced`).
- One file may be held by several records.
- A record gives the `id` of its files; `include` adds them, under `_files`: `id`, `created_at`, `updated_at`, `_version`,
  `name`, `type`, `size`, `digest`, `private`, and `width` and `height` for an image it can read.
- **The type is found in the content**, never taken from what the sender declares. Office documents (Word, Excel, PowerPoint,
  OpenDocument) and EPUB are told from a plain archive by what they contain. Where the content only tells a family, the extension
  of the name says which one: a text is CSV, Markdown or JSON, an old Office document is Word, Excel or PowerPoint. The extension never
  contradicts the content. A text of no known kind is `text/plain`, anything else `application/octet-stream`.

### §8.2 Who may open a file

- **A file follows its records**: it is opened by who may read a field that holds it, of a record they may read (`engine.md` §5).
  A withdrawn record, or a field no longer public, closes it at once. To anyone else it is absent.
- **A private file is never opened by a visitor**, nor by a user as the public, whatever points at it: only by who reads
  a record holding it through one of their roles. It is not included either.
- A file nothing holds yet is opened by who sent it, and by the administrator, who opens every file.
- A write naming a file its author may not open is refused as `unknown_record`, so that nobody opens a file by pointing at it.
- **To send a file**, one is the administrator, or holds a role that may write a table with such a field. Who sent it may change or
  delete it while nothing holds it; once it is held, the administrator alone does.

### §8.3 The routes

| Request                        | Body                    | Answers                                                       |
| ------------------------------ | ----------------------- | ------------------------------------------------------------- |
| `POST /api/files?name=`        | the content itself      | 201, `{"item": {…}}`; `private=true` marks it so              |
| `GET /api/files`               |                         | the files, by page as records are, with their filters and sorts; for the administrator |
| `GET /api/files/{id}`          |                         | the content                                                   |
| `PUT /api/files/{id}?_version=` | the content itself     | `{"item": {…}}`, the content replaced, the `id` kept          |
| `PATCH /api/files/{id}`        | `_version`, then `name` or `private` | `{"item": {…}}`                                  |
| `DELETE /api/files/{id}?_version=` |                     | 204                                                           |

- A content is 50 MiB at most, a setting of the administration (`engine.md` §10): beyond, 413 `too_large`, and nothing is kept.
  An empty one is refused. The other requests keep the size of `engine.md` §6.1.
- A content replaced has to be taken by every field that holds it (`accept`). The tables holding it are signalled as changed (`engine.md` §6.5).
- **The content** is served by ranges, with `nosniff`, its digest as `ETag`, and a policy that forbids it to run anything. Images but
  SVG, sounds, videos, PDF and plain text are shown by the browser; everything else is a download, and so is any file with `download=true`.
- **Kept by the browser**: at the address with `v=` followed by its digest, a file a visitor may open is kept a year by anyone.
  Without it, or when only some may open it, it is asked again each time and no shared cache keeps it. An answer that renews a session is not kept either. A `v` that is no longer the
  digest is answered as if absent from the address.
- `as=visitor` answers as to a visitor, as for the records.

- **Every file answered gives its `url`**, included or not: that of its content, `/api/files/{id}?v=` followed by its digest, under the prefix of the instance, without the domain. It is computed, never stored nor
  filtered by, and does not say that whoever asks may open it.

### §8.4 Reduced images

`width=` with `256`, `512` or `1024` gives an image sent as JPEG, PNG or WebP no wider than that, turned as its camera says, without the
data it carried (place, camera). It is a JPEG when nothing of it is transparent, a PNG otherwise; an image already narrower is given as it is. Another width, or
a file of another type, is refused (`invalid`).

It is made when first asked, two at a time at most, and kept in a cache. An image over 50 million pixels, or 10,000 on a side, and
one that cannot be read here, as an animated WebP, are given as they are. Its rights and its caching are those of the file.

### §8.5 On the disk

- The contents are in `files/` in the work directory, under an internal identifier, never the name they were sent with; the directory is never
  served as such. The reduced images are in `cache/`, which may be deleted at any time and is in no archive.
- **A content is written whole, and on the disk, before the database names it**; a content replaced is another one. An
  interruption leaves at worst a content nothing names.
- **Every hour**, what nothing holds is removed: a file no record holds since a day, and a content no file names. The delay leaves the time to
  save the record a file was sent for. Nothing is removed while an archive is made.
- A content that has disappeared from the disk answers `not_found`, and the log says which.

### §8.6 Links

A record of `_files` is a content, or a **link**: the address of a page or of a video elsewhere. The fields, the order of a list, the rights,
the reuse and the removal after a day are the same for both (§8.1, §8.2).

- The `url` of a link is its address; its `size`, `digest`, `width` and `height` are null, and the null `digest` tells it from a content. The address is `http` or
  `https`, 2048 characters at most, without a user nor a password.
- **Its type is told from the address**: `link/video` for that of one video at YouTube, Vimeo or Dailymotion, a channel or a
  playlist being a page, or for one ending as a video or a stream does; `link/image` for one ending as an image does; `link/page` for any other. So `accept` says what a field takes:
  `link/video`, `link/*`, `image/*`, or `*` for anything. Without it, a field takes any content and no link.
- `POST /api/files/links` takes `url`, `name` and `private`, and answers 201 with `item`. `PATCH` takes `url` for a link, and
  a new type has to be taken by every field that holds it. To ask the content of a link, to replace it by one, or to give a `url` to a content is refused (`invalid`, `url` being `read_only`).
- **Amer never calls the address**: it neither checks that it answers nor reads its title. A project that needs it does it in Go (§9).
- The mark `private` hides the address from the visitors; it does not protect what is at the address.
- The generated client does all this for a front (`engine.md` §6.4).
