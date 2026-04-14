-- Resistors
INSERT INTO resistors (Value, Package, LCSC, Datasheet) VALUES
    ('100',  '0603', 'C25076', 'https://www.lcsc.com/product-detail/C25076.html'),
    ('1k',   '0603', 'C21190', 'https://www.lcsc.com/product-detail/C21190.html'),
    ('4k7',  '0603', 'C23162', 'https://www.lcsc.com/product-detail/C23162.html'),
    ('10k',  '0603', 'C25804', 'https://www.lcsc.com/product-detail/C25804.html'),
    ('22k',  '0603', 'C31850', 'https://www.lcsc.com/product-detail/C31850.html'),
    ('47k',  '0603', 'C25819', 'https://www.lcsc.com/product-detail/C25819.html'),
    ('100k', '0603', 'C25803', 'https://www.lcsc.com/product-detail/C25803.html'),
    ('1M',   '0603', 'C26083', 'https://www.lcsc.com/product-detail/C26083.html');

INSERT INTO resistors (Value, Package, MPN, LCSC, Datasheet) VALUES
    ('1k-0.1%', '0603', 'RT0603BRD071KL', 'C110776', 'https://www.lcsc.com/datasheet/C110776.pdf');

-- Capacitors (SMD ceramic)
INSERT INTO capacitors (Value, Package, LCSC, Datasheet) VALUES
    ('100pF', '0603', 'C14858', 'https://www.lcsc.com/product-detail/C14858.html'),
    ('1n',    '0603', 'C1588',  'https://www.lcsc.com/product-detail/C1588.html'),
    ('100n',  '0603', 'C14663', 'https://www.lcsc.com/product-detail/C14663.html'),
    ('1u',    '0603', 'C15849', 'https://www.lcsc.com/product-detail/C15849.html');

-- Capacitors (electrolytic)
INSERT INTO capacitors (Value, Package, LCSC, Datasheet) VALUES
    ('10u', 'CP_Elec_4x5.7', 'C249817', 'https://www.lcsc.com/product-detail/C249817.html'),
    ('47u', 'CP_Elec_5x5.4', 'C3337',   'https://www.lcsc.com/product-detail/C3337.html');

-- Diodes
INSERT INTO diodes (Value, Package, LCSC, Datasheet) VALUES
    ('1N4148WS', 'SOD-323',  'C2128',  'https://www.lcsc.com/product-detail/C2128.html'),
    ('LED',      'LED_0603', 'C2286',  'https://www.lcsc.com/product-detail/C2286.html'),
    ('SS14',     'SMA',      'C35722', 'https://www.lcsc.com/product-detail/C35722.html');

-- Transistors
INSERT INTO transistors (Value, Package, BJT, Pinout, LCSC, Datasheet) VALUES
    ('MMBT3904', 'SOT-23', 'NPN', 'BEC', 'C20526', 'https://www.lcsc.com/product-detail/C20526.html'),
    ('MMBT3906', 'SOT-23', 'PNP', 'BEC', 'C20527', 'https://www.lcsc.com/product-detail/C20527.html');

-- ICs
INSERT INTO ics (Value, Package, Symbol, MPN, LCSC, Datasheet) VALUES
    ('TL072', 'SOIC-8_3.9x4.9mm_P1.27mm', 'Amplifier_Operational:TL072', 'TL072CDR', 'C37386', 'https://www.lcsc.com/product-detail/C37386.html');
