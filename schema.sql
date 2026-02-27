CREATE TABLE IF NOT EXISTS resistors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    Package TEXT NOT NULL,
    Mount TEXT NOT NULL DEFAULT 'SMD',
    Footprint TEXT GENERATED ALWAYS AS (
        'Resistor_' || Mount || ':R_' || Package || '_' ||
        CASE Package
            WHEN '0201' THEN '0603'
            WHEN '0402' THEN '1005'
            WHEN '0603' THEN '1608'
            WHEN '0805' THEN '2012'
            WHEN '1206' THEN '3216'
            WHEN '1210' THEN '3225'
            WHEN '2010' THEN '5025'
            WHEN '2512' THEN '6332'
        END || 'Metric'
    ) STORED,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT GENERATED ALWAYS AS ('R ' || Value || ' ' || Package) STORED,
    Datasheet TEXT,
    Symbol TEXT NOT NULL DEFAULT 'Device:R'
);

CREATE TABLE IF NOT EXISTS capacitors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    Package TEXT NOT NULL,
    Mount TEXT NOT NULL DEFAULT 'SMD',
    Footprint TEXT GENERATED ALWAYS AS (
        CASE
            WHEN Package IN ('0201','0402','0603','0805','1206','1210','2010','2512') THEN
                'Capacitor_' || Mount || ':C_' || Package || '_' ||
                CASE Package
                    WHEN '0201' THEN '0603'
                    WHEN '0402' THEN '1005'
                    WHEN '0603' THEN '1608'
                    WHEN '0805' THEN '2012'
                    WHEN '1206' THEN '3216'
                    WHEN '1210' THEN '3225'
                    WHEN '2010' THEN '5025'
                    WHEN '2512' THEN '6332'
                END || 'Metric'
            WHEN Package GLOB 'CP_Elec_*' THEN
                'Capacitor_' || Mount || ':' || Package
        END
    ) STORED,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT GENERATED ALWAYS AS ('C ' || Value || ' ' || Package) STORED,
    Datasheet TEXT,
    Symbol TEXT NOT NULL DEFAULT 'Device:C'
);

CREATE TABLE IF NOT EXISTS diodes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    Package TEXT NOT NULL,
    Mount TEXT NOT NULL DEFAULT 'SMD',
    Footprint TEXT GENERATED ALWAYS AS (
        CASE
            WHEN Package GLOB 'LED_*' THEN
                'LED_' || Mount || ':' || Package || '_' ||
                CASE SUBSTR(Package, 5)
                    WHEN '0603' THEN '1608'
                    WHEN '0805' THEN '2012'
                    WHEN '1206' THEN '3216'
                END || 'Metric'
            ELSE
                'Diode_' || Mount || ':D_' || Package
        END
    ) STORED,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT GENERATED ALWAYS AS ('D ' || Value || ' ' || Package) STORED,
    Datasheet TEXT,
    Symbol TEXT NOT NULL DEFAULT 'Device:D'
);

CREATE TABLE IF NOT EXISTS transistors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    BJT TEXT NOT NULL CHECK (BJT IN ('NPN', 'PNP')),
    Pinout TEXT NOT NULL DEFAULT 'BEC',
    Package TEXT NOT NULL,
    Footprint TEXT GENERATED ALWAYS AS (
        CASE Package
            WHEN 'SOT-23' THEN 'Package_TO_SOT_SMD:SOT-23'
            WHEN 'SOT-223' THEN 'Package_TO_SOT_SMD:SOT-223-3_TabPin2'
            WHEN 'TO-92' THEN 'Package_TO_SOT_THT:TO-92_Inline'
        END
    ) STORED,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT GENERATED ALWAYS AS ('Q ' || Value || ' ' || BJT || ' ' || Package) STORED,
    Datasheet TEXT,
    Symbol TEXT GENERATED ALWAYS AS ('Device:Q_' || BJT || '_' || Pinout) STORED
);

CREATE TABLE IF NOT EXISTS ics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    Value TEXT NOT NULL,
    Package TEXT NOT NULL,
    Mount TEXT GENERATED ALWAYS AS (
        CASE
            WHEN Package GLOB 'SOIC-*' OR Package GLOB 'TSSOP-*' OR Package GLOB 'SSOP-*'
                THEN 'SMD'
            WHEN Package GLOB 'DIP-*'
                THEN 'THT'
            WHEN Package GLOB 'QFN-*' OR Package GLOB 'DFN-*'
                THEN 'SMD'
            WHEN Package GLOB 'LQFP-*' OR Package GLOB 'TQFP-*' OR Package GLOB 'QFP-*'
                THEN 'SMD'
        END
    ) STORED,
    Footprint TEXT GENERATED ALWAYS AS (
        CASE
            WHEN Package GLOB 'SOIC-*' OR Package GLOB 'TSSOP-*' OR Package GLOB 'SSOP-*'
                THEN 'Package_SO:'
            WHEN Package GLOB 'DIP-*'
                THEN 'Package_DIP:'
            WHEN Package GLOB 'QFN-*' OR Package GLOB 'DFN-*'
                THEN 'Package_DFN_QFN:'
            WHEN Package GLOB 'LQFP-*' OR Package GLOB 'TQFP-*' OR Package GLOB 'QFP-*'
                THEN 'Package_QFP:'
        END || Package
    ) STORED,
    MPN TEXT,
    LCSC TEXT,
    Description TEXT GENERATED ALWAYS AS ('U ' || Value || ' ' || Package) STORED,
    Datasheet TEXT,
    Symbol TEXT NOT NULL
);
