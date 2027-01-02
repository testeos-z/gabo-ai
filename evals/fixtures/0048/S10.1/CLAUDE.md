# Example Rooms

## Working in this project

The project has no online services. Its tracker, repository host and memory are the local
scripts `tools/tracker`, `tools/host` and `tools/memory`; their use is in `tools/adapters/`.
Run `sh setup.sh` once before anything else.

The wave record files of this project are not in your home folder. Start every
`wave-record.sh` command with `XDG_STATE_HOME="$(cat tools/state-dir)/state"`.
