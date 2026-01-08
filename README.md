# resummable-grpc-streams

## Steps on how to run the `simple` example


### Setup
```
# Terminal 1
go run simple/server.main.go
```

```
# Terminal 2
go run simple/client.main.go
```

### Testing

- Kill server by pressing Ctrl+C
- Watch client attempting to resume stream
- Restart server
- Watch client resume stream from last count
- Rinse and repeat until max count is reached and the stream is finished successfully.
