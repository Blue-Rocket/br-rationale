# How acme starts

Acme reads its config once, before it listens, and a request that arrives while it
reads waits for the listener to open. The config is never read again, so a change to
the file takes effect at the next start.
