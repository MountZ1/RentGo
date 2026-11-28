# Fleet protobuf models

`fleet/v1/fleet.proto` defines shared Garage, Fleet, and ServiceSchedule messages and enums. Generated Go types are checked in at `gen/go/fleet/v1/fleet.pb.go`.

Regenerate from the repository root with `protoc` and `protoc-gen-go` installed:

```powershell
protoc --proto_path=model --go_out=model/gen/go --go_opt=paths=source_relative model/fleet/v1/fleet.proto
```
