CREATE TABLE IF NOT EXISTS resistors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    Package TEXT NOT NULL,
    Mount TEXT NOT NULL DEFAULT 'SMD',
    Footprint TEXT,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT,
    Datasheet TEXT,
    Symbol TEXT NOT NULL DEFAULT 'Device:R',
    Key TEXT UNIQUE
);

CREATE TABLE IF NOT EXISTS capacitors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    Package TEXT NOT NULL,
    Mount TEXT NOT NULL DEFAULT 'SMD',
    Footprint TEXT,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT,
    Datasheet TEXT,
    Symbol TEXT NOT NULL DEFAULT 'Device:C',
    Key TEXT UNIQUE
);

CREATE TABLE IF NOT EXISTS diodes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    Package TEXT NOT NULL,
    Mount TEXT NOT NULL DEFAULT 'SMD',
    Footprint TEXT,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT,
    Datasheet TEXT,
    Symbol TEXT NOT NULL DEFAULT 'Device:D',
    Key TEXT UNIQUE
);

CREATE TABLE IF NOT EXISTS transistors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    BJT TEXT NOT NULL CHECK (BJT IN ('NPN', 'PNP')),
    Pinout TEXT NOT NULL DEFAULT 'BEC',
    Package TEXT NOT NULL,
    Footprint TEXT,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT,
    Datasheet TEXT,
    Symbol TEXT,
    Key TEXT UNIQUE
);

CREATE TABLE IF NOT EXISTS ics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    Package TEXT NOT NULL,
    Mount TEXT,
    Footprint TEXT,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT,
    Datasheet TEXT,
    Symbol TEXT NOT NULL,
    Key TEXT UNIQUE
);

-- Helper expressions reused across triggers
-- Key: sanitize Value (space/hyphen -> _) + _ + Package
-- Resistor Footprint: Resistor_{Mount}:R_{Package}_{MetricSize}Metric
-- Description: {prefix} {Value} {Package}

-- ============ RESISTORS ============
CREATE TRIGGER IF NOT EXISTS resistors_autofill_insert AFTER INSERT ON resistors BEGIN
    UPDATE resistors SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.Package,
        Footprint = 'Resistor_' || NEW.Mount || ':R_' || NEW.Package || '_' ||
            CASE NEW.Package
                WHEN '0201' THEN '0603'
                WHEN '0402' THEN '1005'
                WHEN '0603' THEN '1608'
                WHEN '0805' THEN '2012'
                WHEN '1206' THEN '3216'
                WHEN '1210' THEN '3225'
                WHEN '2010' THEN '5025'
                WHEN '2512' THEN '6332'
            END || 'Metric'
    WHERE id = NEW.id;
END;
CREATE TRIGGER IF NOT EXISTS resistors_autofill_update AFTER UPDATE OF Value, Package, Mount ON resistors BEGIN
    UPDATE resistors SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.Package,
        Footprint = 'Resistor_' || NEW.Mount || ':R_' || NEW.Package || '_' ||
            CASE NEW.Package
                WHEN '0201' THEN '0603'
                WHEN '0402' THEN '1005'
                WHEN '0603' THEN '1608'
                WHEN '0805' THEN '2012'
                WHEN '1206' THEN '3216'
                WHEN '1210' THEN '3225'
                WHEN '2010' THEN '5025'
                WHEN '2512' THEN '6332'
            END || 'Metric'
    WHERE id = NEW.id;
END;

-- ============ CAPACITORS ============
CREATE TRIGGER IF NOT EXISTS capacitors_autofill_insert AFTER INSERT ON capacitors BEGIN
    UPDATE capacitors SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.Package,
        Footprint = CASE
            WHEN NEW.Package IN ('0201','0402','0603','0805','1206','1210','2010','2512') THEN
                'Capacitor_' || NEW.Mount || ':C_' || NEW.Package || '_' ||
                CASE NEW.Package
                    WHEN '0201' THEN '0603'
                    WHEN '0402' THEN '1005'
                    WHEN '0603' THEN '1608'
                    WHEN '0805' THEN '2012'
                    WHEN '1206' THEN '3216'
                    WHEN '1210' THEN '3225'
                    WHEN '2010' THEN '5025'
                    WHEN '2512' THEN '6332'
                END || 'Metric'
            WHEN NEW.Package GLOB 'CP_Elec_*' THEN
                'Capacitor_' || NEW.Mount || ':' || NEW.Package
        END
    WHERE id = NEW.id;
END;
CREATE TRIGGER IF NOT EXISTS capacitors_autofill_update AFTER UPDATE OF Value, Package, Mount ON capacitors BEGIN
    UPDATE capacitors SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.Package,
        Footprint = CASE
            WHEN NEW.Package IN ('0201','0402','0603','0805','1206','1210','2010','2512') THEN
                'Capacitor_' || NEW.Mount || ':C_' || NEW.Package || '_' ||
                CASE NEW.Package
                    WHEN '0201' THEN '0603'
                    WHEN '0402' THEN '1005'
                    WHEN '0603' THEN '1608'
                    WHEN '0805' THEN '2012'
                    WHEN '1206' THEN '3216'
                    WHEN '1210' THEN '3225'
                    WHEN '2010' THEN '5025'
                    WHEN '2512' THEN '6332'
                END || 'Metric'
            WHEN NEW.Package GLOB 'CP_Elec_*' THEN
                'Capacitor_' || NEW.Mount || ':' || NEW.Package
        END
    WHERE id = NEW.id;
END;

-- ============ DIODES ============
CREATE TRIGGER IF NOT EXISTS diodes_autofill_insert AFTER INSERT ON diodes BEGIN
    UPDATE diodes SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.Package,
        Footprint = CASE
            WHEN NEW.Package GLOB 'LED_*' THEN
                'LED_' || NEW.Mount || ':' || NEW.Package || '_' ||
                CASE SUBSTR(NEW.Package, 5)
                    WHEN '0603' THEN '1608'
                    WHEN '0805' THEN '2012'
                    WHEN '1206' THEN '3216'
                END || 'Metric'
            ELSE
                'Diode_' || NEW.Mount || ':D_' || NEW.Package
        END
    WHERE id = NEW.id;
END;
CREATE TRIGGER IF NOT EXISTS diodes_autofill_update AFTER UPDATE OF Value, Package, Mount ON diodes BEGIN
    UPDATE diodes SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.Package,
        Footprint = CASE
            WHEN NEW.Package GLOB 'LED_*' THEN
                'LED_' || NEW.Mount || ':' || NEW.Package || '_' ||
                CASE SUBSTR(NEW.Package, 5)
                    WHEN '0603' THEN '1608'
                    WHEN '0805' THEN '2012'
                    WHEN '1206' THEN '3216'
                END || 'Metric'
            ELSE
                'Diode_' || NEW.Mount || ':D_' || NEW.Package
        END
    WHERE id = NEW.id;
END;

-- ============ TRANSISTORS ============
CREATE TRIGGER IF NOT EXISTS transistors_autofill_insert AFTER INSERT ON transistors BEGIN
    UPDATE transistors SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.BJT || ' ' || NEW.Package,
        Symbol = 'Device:Q_' || NEW.BJT || '_' || NEW.Pinout,
        Footprint = CASE NEW.Package
            WHEN 'SOT-23' THEN 'Package_TO_SOT_SMD:SOT-23'
            WHEN 'SOT-223' THEN 'Package_TO_SOT_SMD:SOT-223-3_TabPin2'
            WHEN 'TO-92' THEN 'Package_TO_SOT_THT:TO-92_Inline'
        END
    WHERE id = NEW.id;
END;
CREATE TRIGGER IF NOT EXISTS transistors_autofill_update AFTER UPDATE OF Value, BJT, Pinout, Package ON transistors BEGIN
    UPDATE transistors SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.BJT || ' ' || NEW.Package,
        Symbol = 'Device:Q_' || NEW.BJT || '_' || NEW.Pinout,
        Footprint = CASE NEW.Package
            WHEN 'SOT-23' THEN 'Package_TO_SOT_SMD:SOT-23'
            WHEN 'SOT-223' THEN 'Package_TO_SOT_SMD:SOT-223-3_TabPin2'
            WHEN 'TO-92' THEN 'Package_TO_SOT_THT:TO-92_Inline'
        END
    WHERE id = NEW.id;
END;

-- ============ ICS ============
CREATE TRIGGER IF NOT EXISTS ics_autofill_insert AFTER INSERT ON ics BEGIN
    UPDATE ics SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.Package,
        Mount = CASE
            WHEN NEW.Package GLOB 'SOIC-*' OR NEW.Package GLOB 'TSSOP-*' OR NEW.Package GLOB 'SSOP-*'
                THEN 'SMD'
            WHEN NEW.Package GLOB 'DIP-*'
                THEN 'THT'
            WHEN NEW.Package GLOB 'QFN-*' OR NEW.Package GLOB 'DFN-*'
                THEN 'SMD'
            WHEN NEW.Package GLOB 'LQFP-*' OR NEW.Package GLOB 'TQFP-*' OR NEW.Package GLOB 'QFP-*'
                THEN 'SMD'
        END,
        Footprint = CASE
            WHEN NEW.Package GLOB 'SOIC-*' OR NEW.Package GLOB 'TSSOP-*' OR NEW.Package GLOB 'SSOP-*'
                THEN 'Package_SO:'
            WHEN NEW.Package GLOB 'DIP-*'
                THEN 'Package_DIP:'
            WHEN NEW.Package GLOB 'QFN-*' OR NEW.Package GLOB 'DFN-*'
                THEN 'Package_DFN_QFN:'
            WHEN NEW.Package GLOB 'LQFP-*' OR NEW.Package GLOB 'TQFP-*' OR NEW.Package GLOB 'QFP-*'
                THEN 'Package_QFP:'
        END || NEW.Package
    WHERE id = NEW.id;
END;
CREATE TRIGGER IF NOT EXISTS ics_autofill_update AFTER UPDATE OF Value, Package ON ics BEGIN
    UPDATE ics SET
        Key = REPLACE(REPLACE(NEW.Value, ' ', '_'), '-', '_') || '_' || NEW.Package,
        Description = REPLACE(REPLACE(NEW.Value, '-', ' '), '_', ' ') || ' ' || NEW.Package,
        Mount = CASE
            WHEN NEW.Package GLOB 'SOIC-*' OR NEW.Package GLOB 'TSSOP-*' OR NEW.Package GLOB 'SSOP-*'
                THEN 'SMD'
            WHEN NEW.Package GLOB 'DIP-*'
                THEN 'THT'
            WHEN NEW.Package GLOB 'QFN-*' OR NEW.Package GLOB 'DFN-*'
                THEN 'SMD'
            WHEN NEW.Package GLOB 'LQFP-*' OR NEW.Package GLOB 'TQFP-*' OR NEW.Package GLOB 'QFP-*'
                THEN 'SMD'
        END,
        Footprint = CASE
            WHEN NEW.Package GLOB 'SOIC-*' OR NEW.Package GLOB 'TSSOP-*' OR NEW.Package GLOB 'SSOP-*'
                THEN 'Package_SO:'
            WHEN NEW.Package GLOB 'DIP-*'
                THEN 'Package_DIP:'
            WHEN NEW.Package GLOB 'QFN-*' OR NEW.Package GLOB 'DFN-*'
                THEN 'Package_DFN_QFN:'
            WHEN NEW.Package GLOB 'LQFP-*' OR NEW.Package GLOB 'TQFP-*' OR NEW.Package GLOB 'QFP-*'
                THEN 'Package_QFP:'
        END || NEW.Package
    WHERE id = NEW.id;
END;
