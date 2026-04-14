# [kicad-db-unified](https://github.com/alexanderbrevig/kicad-db-unified)

> [!NOTE]  
> Just an absolute minimal example of getting a sqlite KiCAD library set up

A minimal KiCad database library. One SQLite database, one `.kicad_dbl` file, all your components — no automation, no tooling, just plain SQL.

Libraries: **R** (resistors), **C** (capacitors), **D** (diodes), **Q** (transistors), **U** (ICs).

For the version with triggers and a CLI tool, see the `main` branch.

## Setup

### 1. Build the database

```sh
sqlite3 parts.db < schema.sql
sqlite3 parts.db < seed.sql
```

### 2. Link in KiCad

1. Open KiCad → **Preferences** → **Manage Database Libraries**
2. Click **Add**, browse to `parts.kicad_dbl` in this repo
3. The libraries **R**, **C**, **D**, **Q**, **U** should now appear in the symbol chooser

### 3. Add a part


```sh
sqlite3 parts.db "INSERT INTO resistors (Value, Package, Footprint, Description) VALUES ('2k2', '0603', 'Resistor_SMD:R_0603_1608Metric', '2k2 0603');"
```

Or edit `seed.sql` and add a new `INSERT` row, then rebuild:

```sh
rm parts.db
sqlite3 parts.db < schema.sql
sqlite3 parts.db < seed.sql
```

## How it works

- `parts.kicad_dbl` — tells KiCad how to connect to the SQLite database via ODBC
- `schema.sql` — table definitions, nothing else
- `seed.sql` — every part with every field spelled out by hand
- `parts.db` — the runtime database (not checked in, built from the SQL files)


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

