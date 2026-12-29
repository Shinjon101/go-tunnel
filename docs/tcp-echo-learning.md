# TCP Echo Server

## 1. Objective

Make a TCP echo server using the net package from the standard library, also understand the tcp byte stream.

## 2. Concepts

- net.Listener
- net.Conn
- io.Reader
- io.Writer
- io.EOF

## 3. Initial Hypothesis

A client sends a message to the server, server sends the message back (equal number of bytes)

## 4. Implementation

- Get the port for the server from the user through run-time argument.
- create a listner with the net package
- pass the connection to a handler fucntion
- read into a byte buffer from the connection if bytes are available from an incoming connection
- write into the same connection from the buffer
- Handle and log errors while reading or writing
- close connection when EOF reached (or error)

## 5. Running it

Terminal 1

```bash
cd cmd/echo-server
go run . 9090 #<port>
```

Terminal 2

```bash
echo 'hello without newline' | ncat 127.0.0.1 9090
```

## 6. Important Points Learned

### TCP is a byte stream

so in my first implementation ```bufio.Reader.ReadBytes('\n')``` I made it new line deliminated, but that's not really what a tcp should be like. So the server should therefore process the number of bytes actually returned by each Read() rather than assuming complete messages.

### Understand ```io.Reader``` and ```io.Writer```

- Read() returns the number of bytes read and an error.

- A read can return both data (n > 0) and an error.

- Received bytes should be processed before handling the error.

- Write() returns the number of bytes written and an error.

### Channels for signalling

The following is a channel made purely for signaling:

```GO
done := make(chan struct{})
```

Used it for the the simple test case for this server, where the actual handle function( running in it's own go routine) returns and then when we close this channel ```close(done)``` it signals the main go routine that it can procced, through ```<-done```

## 7. Limitations

- No connection or read/write deadlines.

- No graceful server shutdown.

- No explicit limit on concurrent connections.
