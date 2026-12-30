# Third-party notices

The base root filesystem recipe is adapted from [11notes/docker-distroless](https://github.com/11notes/docker-distroless/tree/10f46b29bda414da20e5aecfad0f47d62ebb656f), licensed under MIT; the original copyright and full license remain in LICENSE. HHF Technology is responsible for the modifications and operation of this separate recipe. This is not an official upstream image.

Base inputs: Docker Official Alpine 3.23 immutable OCI index; Alpine package architecture-specific immutable SHA256 and signed APK verification. CA certificates and timezone data remain subject to their own upstream notices and licenses. The recipe is not a claim that all packaged third-party content is MIT.

Only data and certificates from the selected Alpine packages are included. Their original APK database records are retained for scanner inventory, but no package manager is present. This is a conservative component-level inventory rather than a claim that every file listed in those records is present.
