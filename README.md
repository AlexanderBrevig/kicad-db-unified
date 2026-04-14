# kicad-db-unified

> TODO: add note about youtube video here !!!

A unified KiCad database library. One SQLite database, one `.kicad_dbl` file, all your components.

Libraries: **R** (resistors), **C** (capacitors), **D** (diodes), **Q** (transistors), **U** (ICs).

## Prerequisites

### SQLite ODBC driver

KiCad talks to the database via ODBC. Install the SQLite3 ODBC driver for your platform:

**Linux (Debian/Ubuntu)**
```sh
sudo apt install libsqliteodbc
```

**Linux (Arch)**
```sh
yay -S sqliteodbc
```

**Linux (NixOS / Nix)**
```sh
nix-env -iA nixpkgs.sqliteodbc
# or add sqliteodbc to your system packages
```

**macOS**
```sh
brew install sqliteodbc
```

**Windows**

Download the installer from http://www.ch-werner.de/sqliteodbc/ and run it.

### Go (to build the CLI)

If you have [Nix](https://nixos.org/) installed, `nix develop` gives you everything. Otherwise install Go 1.21+ and ensure `gcc` is available (needed for CGO/SQLite).

## Setup

### 1. Build the CLI

```sh
cd kidb
go build -o cli .
cd ..
```

Or with Nix:
```sh
nix develop -c bash -c 'cd kidb && go build -o cli .'
```

### 2. Initialize the database

```sh
./kidb/cli init
```

This creates `parts.db` from `schema.sql` and `seed.sql`. If `parts.db` already exists, it backs up to `parts.db.bak` and merges any user-added parts into the fresh database.

### 3. Link in KiCad

1. Open KiCad → **Preferences** → **Manage Symbol Libraries** (or just open a schematic)
2. Go to **Preferences** → **Manage Database Libraries**
3. Click **Add**, browse to `parts.kicad_dbl` in this repo
4. The libraries **R**, **C**, **D**, **Q**, **U** should now appear in the symbol chooser

### 4. Add a part

```sh
./kidb/cli add
```

The interactive wizard walks you through:
- Pick a table (resistors, capacitors, ...)
- Fill in fields with fuzzy-filtered suggestions
- Confirm and insert

Auto-generated fields (Key, Footprint, Description) are computed by database triggers.

### 5. List all parts

```sh
./kidb/cli list
```

## How it works

- `schema.sql` defines the tables and triggers that auto-generate Key, Footprint, Description, and Symbol fields
- `seed.sql` provides a starter set of common components
- `parts.kicad_dbl` tells KiCad how to connect to the SQLite database via ODBC
- `parts.db` is the runtime database (not checked in, built by `init`)
- `kidb/` contains the Go CLI tool for managing the database
