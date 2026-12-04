# Acme specification

What acme is, as a user experiences it.

# 1\. Purpose

Acme serves a config to a user who asks for it, so that the user need not read the
file. A user who asks twice gets the same answer both times.

## 1.1 Reading

The config is read once at startup, so that a user's request never waits on the
disk. A config that cannot be read stops the start.

# 2\. Starting

Acme starts in two steps, each of which a user can see in the log.

1. Read the config.
2. Serve it.
