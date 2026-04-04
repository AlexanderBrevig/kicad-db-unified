-- Resistors
INSERT INTO resistors (Value, Package, Footprint, MPN, Description) VALUES
    ('100',     '0603', 'Resistor_SMD:R_0603_1608Metric', NULL,             '100 0603'),
    ('1k',      '0603', 'Resistor_SMD:R_0603_1608Metric', NULL,             '1k 0603'),
    ('1k-0.1%', '0603', 'Resistor_SMD:R_0603_1608Metric', 'RT0603BRD071KL', '1k 0.1% 0603'),
    ('4k7',     '0603', 'Resistor_SMD:R_0603_1608Metric', NULL,             '4k7 0603'),
    ('10k',  '0603', 'Resistor_SMD:R_0603_1608Metric', NULL, '10k 0603'),
    ('22k',  '0603', 'Resistor_SMD:R_0603_1608Metric', NULL, '22k 0603'),
    ('47k',  '0603', 'Resistor_SMD:R_0603_1608Metric', NULL, '47k 0603'),
    ('100k', '0603', 'Resistor_SMD:R_0603_1608Metric', NULL, '100k 0603'),
    ('1M',   '0603', 'Resistor_SMD:R_0603_1608Metric', NULL, '1M 0603');

-- Capacitors (SMD ceramic)
INSERT INTO capacitors (Value, Package, Footprint, Description) VALUES
    ('100pF', '0603',           'Capacitor_SMD:C_0603_1608Metric', '100pF 0603'),
    ('1n',    '0603',           'Capacitor_SMD:C_0603_1608Metric', '1n 0603'),
    ('100n',  '0603',           'Capacitor_SMD:C_0603_1608Metric', '100n 0603'),
    ('1u',    '0603',           'Capacitor_SMD:C_0603_1608Metric', '1u 0603');

-- Capacitors (electrolytic)
INSERT INTO capacitors (Value, Package, Footprint, Description) VALUES
    ('10u',   'CP_Elec_4x5.7', 'Capacitor_SMD:CP_Elec_4x5.7',    '10u CP_Elec_4x5.7'),
    ('47u',   'CP_Elec_5x5.4', 'Capacitor_SMD:CP_Elec_5x5.4',    '47u CP_Elec_5x5.4');

-- Diodes
INSERT INTO diodes (Value, Package, Footprint, Description) VALUES
    ('1N4148WS', 'SOD-323',  'Diode_SMD:D_SOD-323',        '1N4148WS SOD-323'),
    ('LED',      'LED_0603', 'LED_SMD:LED_0603_1608Metric', 'LED LED_0603'),
    ('SS14',     'SMA',      'Diode_SMD:D_SMA',             'SS14 SMA');

-- Transistors
INSERT INTO transistors (Value, BJT, Package, Footprint, Symbol, Description) VALUES
    ('MMBT3904', 'NPN', 'SOT-23', 'Package_TO_SOT_SMD:SOT-23', 'Device:Q_NPN_BEC', 'MMBT3904 NPN SOT-23'),
    ('MMBT3906', 'PNP', 'SOT-23', 'Package_TO_SOT_SMD:SOT-23', 'Device:Q_PNP_BEC', 'MMBT3906 PNP SOT-23');

-- ICs
INSERT INTO ics (Value, Package, Footprint, Symbol, MPN, Description) VALUES
    ('TL072', 'SOIC-8_3.9x4.9mm_P1.27mm', 'Package_SO:SOIC-8_3.9x4.9mm_P1.27mm', 'Amplifier_Operational:TL072', 'TL072CDR', 'TL072 SOIC-8_3.9x4.9mm_P1.27mm');
