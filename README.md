# ifacelist

`ifacelist` prints the host network interface table: name, MTU, up flag and
CIDR addresses, in a fixed column order. Output is sorted by kernel index so
consecutive runs diff cleanly, which makes the tool useful inside shell
scripts and during interface debugging.

## Behaviour

- `--up-only` drops interfaces whose `FlagUp` bit is clear.
- Addresses are normalised to CIDR form and sorted per interface.
- An interface without addresses renders `-` in the address column.
- Ordering is by index, then name; duplicate indexes keep insertion order.
- `--json` emits the same records as an indented JSON array.
- `--listen 127.0.0.1:8099` serves `GET /interfaces` over HTTP.

## Usage

    go install github.com/ita-novator/ifacelist@latest
    ifacelist --up-only

    NAME         MTU UP   ADDRESSES
    lo         65536 yes  127.0.0.1/8, ::1/128
    eth0        1500 yes  10.0.0.14/24

## Notes and limitations

- MTU is whatever the kernel reports; some tunnels return 0.
- The HTTP endpoint is read-only and meant for local checks.
- IPv6 scope identifiers are not preserved in the table view.

## Tests

    go test ./...
