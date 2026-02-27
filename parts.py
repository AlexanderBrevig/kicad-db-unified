#!/usr/bin/env python3
"""KiCad database library parts manager."""

from __future__ import annotations

import os
import re
import select
import sqlite3
import sys
import termios
import tty
from enum import Enum
from pathlib import Path
from typing import NamedTuple


class CompType(str, Enum):
    R = "R"
    C = "C"
    D = "D"
    Q = "Q"
    IC = "IC"


R = CompType.R
C = CompType.C
D = CompType.D
Q = CompType.Q
IC = CompType.IC

TABLES = {
    R: "resistors",
    C: "capacitors",
    D: "diodes",
    Q: "transistors",
    IC: "ics",
}


class ColumnInfo(NamedTuple):
    name: str
    category: str  # 'skip' | 'required' | 'default' | 'optional'
    default: str | None
    check_values: list[str] | None


def parse_check_constraints(create_sql: str) -> dict[str, list[str]]:
    """Extract CHECK(col IN ('a','b')) constraints from CREATE TABLE SQL."""
    result = {}
    for match in re.finditer(
        r"CHECK\s*\(\s*(\w+)\s+IN\s*\(([^)]+)\)\s*\)", create_sql, re.IGNORECASE
    ):
        col_name = match.group(1)
        values = re.findall(r"'([^']+)'", match.group(2))
        if values:
            result[col_name] = values
    return result


def find_kicad_packages(kicad_path: str, existing_footprints: list[str]) -> list[str]:
    """Scan KiCad .pretty dirs inferred from existing footprints for package names."""
    lib_prefixes = set()
    for fp in existing_footprints:
        if ":" in fp:
            lib_prefixes.add(fp.split(":")[0])
    if not lib_prefixes:
        return []
    fp_dir = Path(kicad_path) / "footprints"
    if not fp_dir.exists():
        return []
    packages = []
    for prefix in sorted(lib_prefixes):
        pretty_dir = fp_dir / f"{prefix}.pretty"
        if pretty_dir.is_dir():
            for mod_file in sorted(pretty_dir.glob("*.kicad_mod")):
                packages.append(mod_file.stem)
    return packages


def search_kicad_symbols(kicad_path: str, value: str) -> list[str]:
    """Search KiCad symbol libraries for exact symbol name matches."""
    symbols_dir = Path(kicad_path) / "symbols"
    if not symbols_dir.exists():
        return []
    target = f'(symbol "{value}"'
    results = []
    for sym_file in sorted(symbols_dir.glob("*.kicad_sym")):
        try:
            content = sym_file.read_text(errors="replace")
        except OSError:
            continue
        if target in content:
            results.append(f"{sym_file.stem}:{value}")
    return results


MAX_VISIBLE = 10


def fuzzy_select(
    prompt: str,
    items: list[tuple[str, str]],
    *,
    allow_custom: bool = True,
    default: str | None = None,
    required: bool = True,
) -> str | None:
    """Interactive fuzzy-search selector.

    Args:
        prompt: Label shown before the input field.
        items: (value, annotation) tuples to search through.
        allow_custom: Whether typed text is accepted when no items match.
        default: Value returned on empty Enter (shown as [default]).
        required: If True, empty submission is rejected when no default.

    Returns:
        Selected or typed value, or None for skipped optional fields.
    """
    if default is not None:
        prefix = f"{prompt} [{default}]"
    elif not required:
        prefix = f"{prompt} (optional)"
    else:
        prefix = prompt

    fd = sys.stdin.fileno()
    old = termios.tcgetattr(fd)
    query = ""
    sel = 0
    height = 0
    UNSET = object()
    result = UNSET

    def filtered():
        if not query:
            return items
        q = query.lower()
        return [(v, a) for v, a in items if q in v.lower()]

    def render():
        nonlocal height, sel
        w = sys.stdout.write
        if height > 0:
            w(f"\033[{height}A\r")
        w(f"\033[K{prefix}: {query}")
        h = 1

        flt = filtered()
        n = min(len(flt), MAX_VISIBLE)
        sel = min(sel, max(0, n - 1))
        vis = flt[:MAX_VISIBLE]

        for i, (val, ann) in enumerate(vis):
            tag = f"  {ann}" if ann else ""
            if i == sel:
                w(f"\r\n\033[K  \033[7m> {val}{tag}\033[0m")
            else:
                w(f"\r\n\033[K    {val}{tag}")
            h += 1

        if not vis and query:
            if allow_custom:
                w(f'\r\n\033[K  \033[2m(Enter to add "{query}")\033[0m')
            else:
                w("\r\n\033[K  \033[2m(no matches)\033[0m")
            h += 1

        if len(flt) > MAX_VISIBLE:
            w(f"\r\n\033[K  \033[2m... {len(flt) - MAX_VISIBLE} more\033[0m")
            h += 1

        for _ in range(max(0, height - h)):
            w("\r\n\033[K")
            h += 1

        if h > 1:
            w(f"\033[{h - 1}A")
        col = len(prefix) + 2 + len(query)
        w(f"\r\033[{col}C")
        sys.stdout.flush()
        height = h

    try:
        tty.setcbreak(fd)
        sys.stdout.write("\n")
        sys.stdout.flush()
        render()

        while True:
            ch = os.read(fd, 1)

            if ch == b"\x1b":
                r, _, _ = select.select([fd], [], [], 0.05)
                if r:
                    seq = os.read(fd, 5)
                    flt = filtered()
                    n = min(len(flt), MAX_VISIBLE)
                    if seq[:2] == b"[A" and sel > 0:
                        sel -= 1
                        render()
                    elif seq[:2] == b"[B" and sel < n - 1:
                        sel += 1
                        render()
                continue

            if ch in (b"\r", b"\n"):
                flt = filtered()
                if flt and 0 <= sel < len(flt):
                    result = flt[sel][0]
                elif not query and default is not None:
                    result = default
                elif query and allow_custom:
                    result = query
                elif not query and not required:
                    result = None
                else:
                    continue
                break

            if ch in (b"\x7f", b"\x08"):
                if query:
                    query = query[:-1]
                    sel = 0
                    render()
                continue

            if ch == b"\x03":
                raise KeyboardInterrupt
            if ch == b"\x04":
                raise EOFError

            if ch == b"\t":
                flt = filtered()
                if flt and 0 <= sel < len(flt):
                    query = flt[sel][0]
                    sel = 0
                    render()
                continue

            if len(ch) == 1 and 32 <= ch[0] <= 126:
                query += ch.decode("ascii")
                sel = 0
                render()
    finally:
        termios.tcsetattr(fd, termios.TCSADRAIN, old)
        w = sys.stdout.write
        if result is not UNSET:
            display = result if result is not None else "-"
            w(f"\r\033[K{prefix}: {display}\r\n\033[J")
        else:
            w(f"\r\033[K\r\n\033[J")
        sys.stdout.flush()

    return result


class PartsDB:
    def __init__(self, db_path: str | Path):
        self.db_path = Path(db_path)
        self.conn = sqlite3.connect(self.db_path)
        self.conn.row_factory = sqlite3.Row

    def init_schema(self, schema_path: str | Path | None = None):
        if schema_path is None:
            schema_path = Path(__file__).parent / "schema.sql"
        self.conn.executescript(Path(schema_path).read_text())

    def seed(self, seed_path: str | Path | None = None):
        if seed_path is None:
            seed_path = Path(__file__).parent / "seed.sql"
        self.conn.executescript(Path(seed_path).read_text())

    def register(
        self,
        comp_type: CompType,
        value: str,
        package: str,
        mount: str = "SMD",
        mpn: str | None = None,
        lcsc: str | None = None,
        datasheet: str | None = None,
        bjt: str | None = None,
        pinout: str | None = None,
        symbol: str | None = None,
    ) -> int:
        table = TABLES[comp_type]
        cols = {"Value": value, "Package": package}
        if comp_type in (R, C, D):
            cols["Mount"] = mount
        if bjt is not None:
            cols["BJT"] = bjt
        if pinout is not None:
            cols["Pinout"] = pinout
        if symbol is not None:
            cols["Symbol"] = symbol
        if mpn is not None:
            cols["MPN"] = mpn
        if lcsc is not None:
            cols["LCSC"] = lcsc
        if datasheet is not None:
            cols["Datasheet"] = datasheet
        col_names = ", ".join(cols)
        placeholders = ", ".join("?" * len(cols))
        cur = self.conn.execute(
            f"INSERT INTO {table} ({col_names}) VALUES ({placeholders})",
            tuple(cols.values()),
        )
        self.conn.commit()
        return cur.lastrowid

    def list(self, comp_type: CompType) -> list[dict]:
        table = TABLES[comp_type]
        cur = self.conn.execute(f"SELECT * FROM {table}")
        return [dict(row) for row in cur.fetchall()]

    def tables(self) -> list[str]:
        cur = self.conn.execute(
            "SELECT name FROM sqlite_master "
            "WHERE type='table' AND name NOT LIKE 'sqlite_%' "
            "ORDER BY name"
        )
        return [row["name"] for row in cur.fetchall()]

    def column_info(self, table: str) -> list[ColumnInfo]:
        cur = self.conn.execute(
            "SELECT sql FROM sqlite_master WHERE type='table' AND name=?", (table,)
        )
        create_sql = cur.fetchone()["sql"]
        checks = parse_check_constraints(create_sql)

        cur = self.conn.execute(f"PRAGMA table_xinfo({table})")
        columns = []
        for row in cur.fetchall():
            name, notnull, dflt_value = row["name"], row["notnull"], row["dflt_value"]
            pk, hidden = row["pk"], row["hidden"]

            if pk == 1:
                category = "skip"
            elif hidden in (2, 3):
                category = "skip"
            elif notnull == 1 and dflt_value is None:
                category = "required"
            elif notnull == 1 and dflt_value is not None:
                category = "default"
            else:
                category = "optional"

            default = dflt_value.strip("'") if dflt_value is not None else None
            columns.append(ColumnInfo(name, category, default, checks.get(name)))
        return columns

    def suggestions(self, table: str, column: str) -> list[tuple[str, int]]:
        cur = self.conn.execute(
            f"SELECT [{column}], COUNT(*) AS cnt FROM [{table}] "
            f"WHERE [{column}] IS NOT NULL "
            f"GROUP BY [{column}] ORDER BY cnt DESC LIMIT 20"
        )
        return [(row[0], row[1]) for row in cur.fetchall()]

    def insert_and_return(self, table: str, data: dict) -> dict:
        col_names = ", ".join(f"[{c}]" for c in data)
        placeholders = ", ".join("?" * len(data))
        cur = self.conn.execute(
            f"INSERT INTO [{table}] ({col_names}) VALUES ({placeholders})",
            tuple(data.values()),
        )
        self.conn.commit()
        row_id = cur.lastrowid
        cur = self.conn.execute(f"SELECT * FROM [{table}] WHERE id = ?", (row_id,))
        return dict(cur.fetchone())

    def close(self):
        self.conn.close()

    def __enter__(self):
        return self

    def __exit__(self, *args):
        self.close()


def interactive_add(db: PartsDB, kicad_path: str | None):
    try:
        _interactive_add_impl(db, kicad_path)
    except (KeyboardInterrupt, EOFError):
        print("\nCancelled.")


def _interactive_add_impl(db: PartsDB, kicad_path: str | None):
    table_list = db.tables()
    if not table_list:
        print("No tables found. Run 'python3 parts.py init' first.")
        return

    table = fuzzy_select(
        "Table", [(t, "") for t in table_list], allow_custom=False
    )
    if table is None:
        return

    columns = db.column_info(table)
    data = {}
    value_entered = None
    symbol_needs_search = any(
        c.name == "Symbol" and c.category == "required" for c in columns
    )

    for col in columns:
        if col.category == "skip":
            continue

        items: list[tuple[str, str]] = []
        allow_custom = True

        if col.check_values:
            items = [(v, "") for v in col.check_values]
            allow_custom = False
        else:
            existing = db.suggestions(table, col.name)
            items = [(val, f"({count})") for val, count in existing]

            if col.name == "Package" and kicad_path:
                cur = db.conn.execute(f"SELECT DISTINCT Footprint FROM [{table}]")
                fps = [row[0] for row in cur.fetchall() if row[0]]
                kicad_pkgs = find_kicad_packages(kicad_path, fps)
                existing_vals = {v for v, _ in existing}
                items += [
                    (p, "KiCad") for p in kicad_pkgs if p not in existing_vals
                ]

            if (
                col.name == "Symbol"
                and symbol_needs_search
                and kicad_path
                and value_entered
            ):
                kicad_syms = search_kicad_symbols(kicad_path, value_entered)
                items += [(s, "KiCad") for s in kicad_syms]

        result = fuzzy_select(
            col.name,
            items,
            allow_custom=allow_custom,
            default=col.default if col.category == "default" else None,
            required=col.category != "optional",
        )

        if result is not None:
            data[col.name] = result
        if col.name == "Value" and result:
            value_entered = result

    confirm = input(f"\nConfirm insert into {table}? [Y/n] ").strip().lower()
    if confirm in ("n", "no"):
        print("Cancelled.")
        return

    try:
        row = db.insert_and_return(table, data)
    except sqlite3.IntegrityError as e:
        print(f"\nError: {e}")
        return

    max_name = max(len(c.name) for c in columns if c.name != "id")
    print(f"\n\u2713 Inserted id={row['id']}:")
    for col in columns:
        if col.name == "id":
            continue
        val = row.get(col.name)
        if val is None:
            continue
        tag = "  \u2190 generated" if col.category == "skip" else ""
        print(f"  {col.name:<{max_name}}  {val}{tag}")


def main():
    if len(sys.argv) < 2:
        print("Usage: python parts.py <init|list|add>")
        print("  init  - Create parts.sqlite from schema.sql + seed.sql")
        print("  list  - Show all parts")
        print("  add   - Interactive part entry wizard")
        sys.exit(1)

    cmd = sys.argv[1]

    if cmd == "init":
        db_path = Path(__file__).parent / "parts.sqlite"
        if db_path.exists():
            db_path.unlink()
        with PartsDB(db_path) as db:
            db.init_schema()
            db.seed()
        print(f"Created {db_path}")

    elif cmd == "list":
        db_path = Path(__file__).parent / "parts.sqlite"
        with PartsDB(db_path) as db:
            for ct in CompType:
                rows = db.list(ct)
                if rows:
                    print(f"\n--- {TABLES[ct]} ({len(rows)}) ---")
                    for r in rows:
                        mount = f"  {r['Mount']:3s}" if "Mount" in r.keys() else ""
                        print(
                            f"  {r['id']:3d}  {r['Value']:10s}  {r['Package']:16s}"
                            f"{mount}  {r['Footprint']}"
                        )

    elif cmd == "add":
        db_path = Path(__file__).parent / "parts.sqlite"
        if not db_path.exists():
            print("Database not found. Run 'python3 parts.py init' first.")
            sys.exit(1)
        kicad_path = os.environ.get("KICAD_LIBRARY_PATH", "/usr/share/kicad")
        if not Path(kicad_path).exists():
            kicad_path = None
        with PartsDB(db_path) as db:
            interactive_add(db, kicad_path)

    else:
        print(f"Unknown command: {cmd}")
        sys.exit(1)


if __name__ == "__main__":
    main()
