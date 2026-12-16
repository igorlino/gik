# Security

Report a vulnerability through GitHub's private vulnerability reporting on this repository (Security, then Report a vulnerability).
Do not open a public issue for it.

gik starts programs with an argument list, never through a shell, and passes only absolute paths to them.
It has no dependencies outside the Go standard library.
