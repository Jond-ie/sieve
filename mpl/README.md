# MPL 2.0 source

These files are used in Sieve's DNS service and are under the Mozilla Public License 2.0 (https://mozilla.org/MPL/2.0/).

- `stamp/stamp.go`: turns selected blocklists into a Rethink DNS stamp. Adapted from `intra/dnsx/rethinkdns.go` in [celzero/firestack](https://github.com/celzero/firestack); the changes are noted at the top of the file.
- `gotrie/`: [celzero/gotrie](https://github.com/celzero/gotrie) at v0.0.0-20250314130138-a2756ab2f6bd, unchanged.

They match Sieve 1.0.0~beta1.
