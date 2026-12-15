---
name: rpc-proto-scaffold
description: >-
  Adds or extends gRPC contracts in demo-rpc-proto: a new domain/service, a new
  RPC or new fields, following the v1 conventions (AIP naming, protovalidate,
  page tokens, request_id, debug_redact), then regenerates and checks. Use when
  asked for a new RPC, a new proto, new fields, or a contract for
  demo-rpc-server.
---

# RPC contract scaffold

Rules live in [CLAUDE.md](../../../CLAUDE.md) ("Writing a contract", "Evolving a contract"). Read it first.

## Steps

1. **New domain**: `<domain>/v1/<domain>.proto`, no `go_package` option (buf managed mode sets it):

```protobuf
syntax = "proto3";

package note.v1;

import "buf/validate/validate.proto";

// NoteService manages the calling user's notes.
service NoteService {
  // GetNote returns one of the user's notes. NOT_FOUND if it does not exist or is not theirs.
  rpc GetNote(GetNoteRequest) returns (GetNoteResponse) {
    option idempotency_level = NO_SIDE_EFFECTS;
  }
  // CreateNote adds a note. Retrying with the same request_id returns the first note.
  rpc CreateNote(CreateNoteRequest) returns (CreateNoteResponse) {
    option idempotency_level = IDEMPOTENT;
  }
}

// Note is one note.
message Note {
  // Note id.
  int64 id = 1;
  // Note text, written by the user.
  string text = 2 [debug_redact = true];
}

message GetNoteRequest {
  // Note id.
  int64 id = 1 [(buf.validate.field).int64.gt = 0];
}

message GetNoteResponse {
  Note note = 1;
}

message CreateNoteRequest {
  // Client-generated UUID; reuse it when retrying.
  string request_id = 1 [
    (buf.validate.field).required = true,
    (buf.validate.field).string.uuid = true
  ];
  // Note text.
  string text = 2 [(buf.validate.field).string = {min_len: 1, max_len: 2000}];
}

message CreateNoteResponse {
  Note note = 1;
}
```

2. **Existing domain**: only add RPCs, messages and fields with new numbers; never renumber, retype or
   rename. No current-user field in requests.
3. Add valid/invalid cases for every new request to `internal/contract/contract_test.go`, and list
   new personal-data fields in `TestPersonalDataMarkedDebugRedact`.
4. `make format generate check`, then `make breaking`.
5. Update `CHANGELOG.md` (Unreleased), ask the human to tag a release, and name the consumers to
   update (demo-rpc-server controllers, demo-app-api client). Do not edit their go.mod.

## Done checklist

- [ ] Every request field has a validation rule; personal data has `debug_redact`
- [ ] `make check` and `make breaking` pass
- [ ] CHANGELOG updated; tag requested; consumers listed
