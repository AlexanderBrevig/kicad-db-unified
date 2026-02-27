"""Tests for the KiCad parts database library."""

import pytest
from pathlib import Path

from parts import (
    PartsDB, R, C, D, Q, IC, CompType,
    ColumnInfo, parse_check_constraints, find_kicad_packages, search_kicad_symbols,
)


@pytest.fixture
def db(tmp_path):
    db_path = tmp_path / "test.sqlite"
    schema_path = Path(__file__).parent / "schema.sql"
    with PartsDB(db_path) as db:
        db.init_schema(schema_path)
        yield db


@pytest.fixture
def seeded_db(tmp_path):
    db_path = tmp_path / "test.sqlite"
    schema_path = Path(__file__).parent / "schema.sql"
    seed_path = Path(__file__).parent / "seed.sql"
    with PartsDB(db_path) as db:
        db.init_schema(schema_path)
        db.seed(seed_path)
        yield db


# --- Footprint computation (SQL generated column) ---


class TestFootprint:
    @pytest.mark.parametrize("package,expected", [
        ("0402", "Resistor_SMD:R_0402_1005Metric"),
        ("0603", "Resistor_SMD:R_0603_1608Metric"),
        ("0805", "Resistor_SMD:R_0805_2012Metric"),
        ("1206", "Resistor_SMD:R_1206_3216Metric"),
    ])
    def test_resistor(self, db, package, expected):
        db.register(R, "10k", package)
        assert db.list(R)[-1]["Footprint"] == expected

    @pytest.mark.parametrize("package,expected", [
        ("0603", "Capacitor_SMD:C_0603_1608Metric"),
        ("0805", "Capacitor_SMD:C_0805_2012Metric"),
        ("CP_Elec_4x5.7", "Capacitor_SMD:CP_Elec_4x5.7"),
    ])
    def test_capacitor(self, db, package, expected):
        db.register(C, "100n", package)
        assert db.list(C)[-1]["Footprint"] == expected

    def test_capacitor_elec_tht(self, db):
        db.register(C, "10u", "CP_Elec_4x5.7", mount="THT")
        assert db.list(C)[-1]["Footprint"] == "Capacitor_THT:CP_Elec_4x5.7"

    @pytest.mark.parametrize("package,expected", [
        ("SOD-323", "Diode_SMD:D_SOD-323"),
        ("SMA", "Diode_SMD:D_SMA"),
        ("LED_0603", "LED_SMD:LED_0603_1608Metric"),
    ])
    def test_diode(self, db, package, expected):
        db.register(D, "1N4148WS", package)
        assert db.list(D)[-1]["Footprint"] == expected

    @pytest.mark.parametrize("package,expected", [
        ("SOT-23", "Package_TO_SOT_SMD:SOT-23"),
        ("SOT-223", "Package_TO_SOT_SMD:SOT-223-3_TabPin2"),
        ("TO-92", "Package_TO_SOT_THT:TO-92_Inline"),
    ])
    def test_transistor(self, db, package, expected):
        db.register(Q, "MMBT3904", package, bjt="NPN", pinout="BEC")
        assert db.list(Q)[-1]["Footprint"] == expected

    @pytest.mark.parametrize("package,expected", [
        ("SOIC-8_3.9x4.9mm_P1.27mm", "Package_SO:SOIC-8_3.9x4.9mm_P1.27mm"),
        ("DIP-8_W7.62mm", "Package_DIP:DIP-8_W7.62mm"),
        ("TSSOP-8_4.4x3mm_P0.65mm", "Package_SO:TSSOP-8_4.4x3mm_P0.65mm"),
    ])
    def test_ic(self, db, package, expected):
        db.register(IC, "TL072", package, symbol="Amplifier_Operational:TL072")
        assert db.list(IC)[-1]["Footprint"] == expected


# --- Schema ---


class TestSchema:
    def test_tables_exist(self, db):
        cur = db.conn.execute(
            "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"
        )
        tables = {row["name"] for row in cur.fetchall()}
        assert tables == {"resistors", "capacitors", "diodes", "transistors", "ics"}

    def test_autoincrement(self, db):
        db.register(R, "1k", "0603")
        cur = db.conn.execute("SELECT * FROM sqlite_sequence WHERE name='resistors'")
        row = cur.fetchone()
        assert row is not None
        assert row["seq"] >= 1


# --- Register + List ---


class TestRegister:
    def test_returns_id(self, db):
        assert db.register(R, "10k", "0805") == 1

    def test_autoincrement_ids(self, db):
        id1 = db.register(R, "10k", "0805")
        id2 = db.register(R, "22k", "0805")
        assert id2 == id1 + 1

    def test_mount_default_smd(self, db):
        db.register(R, "10k", "0805")
        assert db.list(R)[0]["Mount"] == "SMD"

    def test_generated_description(self, db):
        db.register(R, "10k", "0805")
        assert db.list(R)[0]["Description"] == "R 10k 0805"

    def test_optional_fields(self, db):
        db.register(R, "10k", "0603", lcsc="C25804", datasheet="https://example.com")
        row = db.list(R)[0]
        assert row["LCSC"] == "C25804"
        assert row["Datasheet"] == "https://example.com"

    def test_default_symbol(self, db):
        db.register(R, "10k", "0603")
        db.register(C, "100n", "0603")
        db.register(D, "1N4148WS", "SOD-323")
        assert db.list(R)[0]["Symbol"] == "Device:R"
        assert db.list(C)[0]["Symbol"] == "Device:C"
        assert db.list(D)[0]["Symbol"] == "Device:D"


# --- Seed data ---


class TestSeed:
    def test_resistor_count(self, seeded_db):
        assert len(seeded_db.list(R)) == 8

    def test_capacitor_count(self, seeded_db):
        assert len(seeded_db.list(C)) == 6

    def test_diode_count(self, seeded_db):
        assert len(seeded_db.list(D)) == 3

    def test_transistor_count(self, seeded_db):
        assert len(seeded_db.list(Q)) == 2

    def test_ic_count(self, seeded_db):
        assert len(seeded_db.list(IC)) == 1

    def test_all_footprints_populated(self, seeded_db):
        for ct in CompType:
            for row in seeded_db.list(ct):
                assert row["Footprint"] is not None, f"{ct.value} id={row['id']} has NULL Footprint"

    def test_register_after_seed(self, seeded_db):
        new_id = seeded_db.register(R, "330k", "0805")
        assert new_id > 8


# --- Transistor-specific ---


class TestTransistor:
    @pytest.mark.parametrize("bjt,pinout,expected", [
        ("NPN", "BEC", "Device:Q_NPN_BEC"),
        ("PNP", "BEC", "Device:Q_PNP_BEC"),
        ("NPN", "ECB", "Device:Q_NPN_ECB"),
    ])
    def test_symbol_generation(self, db, bjt, pinout, expected):
        db.register(Q, "MMBT3904", "SOT-23", bjt=bjt, pinout=pinout)
        assert db.list(Q)[-1]["Symbol"] == expected

    def test_generated_description(self, db):
        db.register(Q, "MMBT3904", "SOT-23", bjt="NPN", pinout="BEC")
        assert db.list(Q)[0]["Description"] == "Q MMBT3904 NPN SOT-23"

    def test_pinout_defaults_bec(self, db):
        db.register(Q, "MMBT3904", "SOT-23", bjt="NPN")
        assert db.list(Q)[0]["Pinout"] == "BEC"
        assert db.list(Q)[0]["Symbol"] == "Device:Q_NPN_BEC"


# --- IC-specific ---


class TestIC:
    def test_explicit_symbol_stored(self, db):
        db.register(IC, "TL072", "SOIC-8_3.9x4.9mm_P1.27mm", symbol="Amplifier_Operational:TL072")
        assert db.list(IC)[0]["Symbol"] == "Amplifier_Operational:TL072"

    def test_symbol_required(self, db):
        with pytest.raises(Exception):
            db.register(IC, "TL072", "SOIC-8_3.9x4.9mm_P1.27mm")

    def test_generated_description(self, db):
        db.register(IC, "TL072", "SOIC-8_3.9x4.9mm_P1.27mm", symbol="Amplifier_Operational:TL072")
        assert db.list(IC)[0]["Description"] == "U TL072 SOIC-8_3.9x4.9mm_P1.27mm"

    def test_generated_mount(self, db):
        db.register(IC, "TL072", "SOIC-8_3.9x4.9mm_P1.27mm", symbol="Amplifier_Operational:TL072")
        assert db.list(IC)[0]["Mount"] == "SMD"
        db.register(IC, "TL072", "DIP-8_W7.62mm", symbol="Amplifier_Operational:TL072")
        assert db.list(IC)[-1]["Mount"] == "THT"


# --- Reflection / column classification ---


class TestReflection:
    def test_resistor_column_classification(self, db):
        cols = db.column_info("resistors")
        by_name = {c.name: c for c in cols}
        assert by_name["id"].category == "skip"
        assert by_name["Value"].category == "required"
        assert by_name["Package"].category == "required"
        assert by_name["Mount"].category == "default"
        assert by_name["Mount"].default == "SMD"
        assert by_name["Footprint"].category == "skip"
        assert by_name["Description"].category == "skip"
        assert by_name["Symbol"].category == "default"
        assert by_name["Symbol"].default == "Device:R"
        assert by_name["MPN"].category == "optional"
        assert by_name["LCSC"].category == "optional"
        assert by_name["Datasheet"].category == "optional"

    def test_transistor_check_constraint_parsed(self, db):
        cols = db.column_info("transistors")
        by_name = {c.name: c for c in cols}
        assert by_name["BJT"].check_values == ["NPN", "PNP"]

    def test_ic_symbol_is_required_not_generated(self, db):
        cols = db.column_info("ics")
        by_name = {c.name: c for c in cols}
        assert by_name["Symbol"].category == "required"
        assert by_name["Symbol"].check_values is None

    def test_transistor_symbol_is_generated(self, db):
        cols = db.column_info("transistors")
        by_name = {c.name: c for c in cols}
        assert by_name["Symbol"].category == "skip"

    def test_suggestions_frequency_order(self, seeded_db):
        suggestions = seeded_db.suggestions("resistors", "Package")
        assert len(suggestions) > 0
        assert suggestions[0][0] == "0603"
        assert suggestions[0][1] == 8

    def test_suggestions_empty_table(self, db):
        assert db.suggestions("resistors", "Package") == []

    def test_insert_and_return_includes_generated(self, db):
        row = db.insert_and_return("resistors", {"Value": "10k", "Package": "0603"})
        assert row["Value"] == "10k"
        assert row["Package"] == "0603"
        assert row["Footprint"] is not None
        assert row["Description"] == "R 10k 0603"
        assert row["Mount"] == "SMD"
        assert row["Symbol"] == "Device:R"

    def test_parse_check_single_constraint(self):
        sql = "CREATE TABLE t (BJT TEXT CHECK (BJT IN ('NPN', 'PNP')))"
        assert parse_check_constraints(sql) == {"BJT": ["NPN", "PNP"]}

    def test_parse_check_no_constraint(self):
        sql = "CREATE TABLE t (Value TEXT NOT NULL)"
        assert parse_check_constraints(sql) == {}


# --- KiCad helper functions ---


class TestKicadHelpers:
    def test_find_packages_from_pretty_dir(self, tmp_path):
        pretty_dir = tmp_path / "footprints" / "Package_SO.pretty"
        pretty_dir.mkdir(parents=True)
        (pretty_dir / "SOIC-8_3.9x4.9mm_P1.27mm.kicad_mod").touch()
        (pretty_dir / "SOIC-14_3.9x8.7mm_P1.27mm.kicad_mod").touch()

        result = find_kicad_packages(str(tmp_path), ["Package_SO:SOIC-8_3.9x4.9mm_P1.27mm"])
        assert "SOIC-8_3.9x4.9mm_P1.27mm" in result
        assert "SOIC-14_3.9x8.7mm_P1.27mm" in result

    def test_find_packages_no_existing_footprints(self, tmp_path):
        assert find_kicad_packages(str(tmp_path), []) == []

    def test_find_packages_missing_path(self):
        assert find_kicad_packages("/nonexistent/path", ["Pkg:Foo"]) == []

    def test_search_symbols_match(self, tmp_path):
        sym_dir = tmp_path / "symbols"
        sym_dir.mkdir()
        (sym_dir / "Amplifier_Operational.kicad_sym").write_text(
            '(kicad_symbol_lib\n'
            '  (symbol "NE5532"\n'
            '    (symbol "NE5532_0_1"\n'
            '    )\n'
            '  )\n'
            ')\n'
        )
        result = search_kicad_symbols(str(tmp_path), "NE5532")
        assert result == ["Amplifier_Operational:NE5532"]

    def test_search_symbols_no_match(self, tmp_path):
        sym_dir = tmp_path / "symbols"
        sym_dir.mkdir()
        (sym_dir / "Device.kicad_sym").write_text(
            '(kicad_symbol_lib\n  (symbol "LM358"\n  )\n)\n'
        )
        assert search_kicad_symbols(str(tmp_path), "NE5532") == []

    def test_search_symbols_missing_dir(self, tmp_path):
        assert search_kicad_symbols(str(tmp_path), "NE5532") == []
