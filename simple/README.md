# Simple Resummable Stream Approach

This directory contains a simple implementation of a resummable gRPC stream client. The client maintains a cursor (`lastCount`) in memory and sends it back to the server upon reconnection to resume the stream from where it left off.

## Limitations

- The client must keep track of the 'last-processed' state in memory. This means if the client crashes or gets interrupted (kill -9) the state would be resetted.
- Indefinite retries: On the real world, retry backoffs and 'giving-up' strategies would have to be added to ensure maximum reliability.
- The strategy of keeping track of the 'last processed id' might not be viable depending on the type of data that is being sent to the stream.
    - For example: In the real world, if the data does not contain some kind of ID that could be used on the server-side to resume the stream on a strategic position, resuming the stream becomes more difficult or impossible. Keeping track of connection-specific streams in-memory for the sake of maximum consistency can be quite costly in terms of the amount of memory needed.