-- Demo catalog data. Safe to run repeatedly: existing rows are skipped.
-- psql "$DB_URL" -f resources/demo_catalog_data.sql

BEGIN;

INSERT INTO catalog.store_brands (title)
VALUES ('Cube'),
       ('Trek'),
       ('Specialized'),
       ('Canyon'),
       ('Giant'),
       ('Shimano'),
       ('Giro')
ON CONFLICT (title) DO NOTHING;

-- top level categories
INSERT INTO catalog.store_categories (title)
VALUES ('Bikes'),
       ('Components'),
       ('Accessories')
ON CONFLICT (title) DO NOTHING;

-- subcategories
INSERT INTO catalog.store_categories (title, parent_id)
VALUES ('Mountain', (SELECT id FROM catalog.store_categories WHERE title = 'Bikes')),
       ('Road', (SELECT id FROM catalog.store_categories WHERE title = 'Bikes')),
       ('Gravel', (SELECT id FROM catalog.store_categories WHERE title = 'Bikes')),
       ('City', (SELECT id FROM catalog.store_categories WHERE title = 'Bikes')),
       ('E-Bikes', (SELECT id FROM catalog.store_categories WHERE title = 'Bikes')),
       ('Drivetrain', (SELECT id FROM catalog.store_categories WHERE title = 'Components')),
       ('Brakes', (SELECT id FROM catalog.store_categories WHERE title = 'Components')),
       ('Helmets', (SELECT id FROM catalog.store_categories WHERE title = 'Accessories'))
ON CONFLICT (title) DO NOTHING;

INSERT INTO catalog.store_products (title, category_id, brand_id, short_description, description)
SELECT p.title, c.id, b.id, p.short_description, p.description
FROM (VALUES ('Cube Reaction C:62 Pro', 'Mountain', 'Cube',
              'Carbon hardtail for cross-country racing.',
              'Lightweight C:62 carbon frame, 100 mm fork, Shimano Deore XT 12-speed drivetrain and hydraulic disc brakes.'),
             ('Trek Fuel EX 8', 'Mountain', 'Trek',
              'Versatile full-suspension trail bike.',
              'Alpha Platinum aluminium frame with 140 mm rear travel, 150 mm fork and Shimano XT 12-speed.'),
             ('Specialized Tarmac SL7 Comp', 'Road', 'Specialized',
              'Aero and lightweight race bike.',
              'FACT 10r carbon frame, Shimano 105 Di2 electronic groupset and DT Swiss wheels.'),
             ('Canyon Ultimate CF SL 7', 'Road', 'Canyon',
              'All-round carbon road bike.',
              'CF SL carbon frame and fork, Shimano 105 groupset, tubeless-ready wheels.'),
             ('Canyon Grizl CF SL 7', 'Gravel', 'Canyon',
              'Adventure-ready gravel bike.',
              'Carbon frame with bikepacking mounts, clearance for 50 mm tyres and Shimano GRX drivetrain.'),
             ('Cube Hyde Race', 'City', 'Cube',
              'Fast urban bike with belt drive.',
              'Aluminium frame, Gates carbon belt drive, Shimano Alfine 8-speed hub and integrated lights.'),
             ('Giant Explore E+ 2', 'E-Bikes', 'Giant',
              'Trekking e-bike for long tours.',
              'SyncDrive Sport motor with 85 Nm torque, 625 Wh battery, rack and fenders included.'),
             ('Shimano Deore XT M8100 Cassette', 'Drivetrain', 'Shimano',
              '12-speed MTB cassette.',
              'Hyperglide+ cassette for smooth shifting under load. Micro Spline freehub required.'),
             ('Shimano XT M8120 Disc Brake', 'Brakes', 'Shimano',
              '4-piston hydraulic disc brake.',
              'Trail and enduro brake with ServoWave lever and ICE-TECH pads. Sold per wheel.'),
             ('Giro Aether Spherical MIPS', 'Helmets', 'Giro',
              'Premium road helmet with MIPS.',
              'Spherical technology with MIPS for rotational impact protection and excellent ventilation.'))
         AS p(title, category, brand, short_description, description)
         JOIN catalog.store_categories c ON c.title = p.category
         JOIN catalog.store_brands b ON b.title = p.brand
ON CONFLICT (title) DO NOTHING;

INSERT INTO catalog.store_product_variants (product_id, title, price, currency, sku, barcode)
SELECT pr.id, v.title, v.price, 'EUR', v.sku, v.barcode
FROM (VALUES ('Cube Reaction C:62 Pro', 'Size S', 2199.00, 'CUBE-RC62P-S', '4054793000011'),
             ('Cube Reaction C:62 Pro', 'Size M', 2199.00, 'CUBE-RC62P-M', '4054793000028'),
             ('Cube Reaction C:62 Pro', 'Size L', 2199.00, 'CUBE-RC62P-L', '4054793000035'),
             ('Cube Reaction C:62 Pro', 'Size XL', 2249.00, 'CUBE-RC62P-XL', '4054793000042'),
             ('Trek Fuel EX 8', 'Size M', 4299.00, 'TREK-FEX8-M', '0601842000013'),
             ('Trek Fuel EX 8', 'Size L', 4299.00, 'TREK-FEX8-L', '0601842000020'),
             ('Trek Fuel EX 8', 'Size XL', 4299.00, 'TREK-FEX8-XL', '0601842000037'),
             ('Specialized Tarmac SL7 Comp', '52 cm', 4500.00, 'SPEC-TSL7C-52', '0888818000014'),
             ('Specialized Tarmac SL7 Comp', '54 cm', 4500.00, 'SPEC-TSL7C-54', '0888818000021'),
             ('Specialized Tarmac SL7 Comp', '56 cm', 4500.00, 'SPEC-TSL7C-56', '0888818000038'),
             ('Canyon Ultimate CF SL 7', 'Size S', 2399.00, 'CAN-ULT7-S', '4062504000015'),
             ('Canyon Ultimate CF SL 7', 'Size M', 2399.00, 'CAN-ULT7-M', '4062504000022'),
             ('Canyon Ultimate CF SL 7', 'Size L', 2399.00, 'CAN-ULT7-L', '4062504000039'),
             ('Canyon Grizl CF SL 7', 'Size M', 2299.00, 'CAN-GRZ7-M', '4062504000046'),
             ('Canyon Grizl CF SL 7', 'Size L', 2299.00, 'CAN-GRZ7-L', '4062504000053'),
             ('Cube Hyde Race', 'Size M, Black', 1299.00, 'CUBE-HYDR-M-BK', '4054793000059'),
             ('Cube Hyde Race', 'Size L, Black', 1299.00, 'CUBE-HYDR-L-BK', '4054793000066'),
             ('Cube Hyde Race', 'Size M, Grey', 1299.00, 'CUBE-HYDR-M-GR', '4054793000073'),
             ('Giant Explore E+ 2', 'Size M', 3599.00, 'GNT-EXPE2-M', '4710069000017'),
             ('Giant Explore E+ 2', 'Size L', 3599.00, 'GNT-EXPE2-L', '4710069000024'),
             ('Shimano Deore XT M8100 Cassette', '10-45T', 129.95, 'SHI-CSM8100-1045', '4550170000018'),
             ('Shimano Deore XT M8100 Cassette', '10-51T', 139.95, 'SHI-CSM8100-1051', '4550170000025'),
             ('Shimano XT M8120 Disc Brake', 'Front', 159.00, 'SHI-BRM8120-F', '4550170000032'),
             ('Shimano XT M8120 Disc Brake', 'Rear', 164.00, 'SHI-BRM8120-R', '4550170000049'),
             ('Giro Aether Spherical MIPS', 'Size S, White', 299.95, 'GIRO-AETH-S-WH', '0768686000011'),
             ('Giro Aether Spherical MIPS', 'Size M, White', 299.95, 'GIRO-AETH-M-WH', '0768686000028'),
             ('Giro Aether Spherical MIPS', 'Size M, Matte Black', 299.95, 'GIRO-AETH-M-BK', '0768686000035'),
             ('Giro Aether Spherical MIPS', 'Size L, Matte Black', 299.95, 'GIRO-AETH-L-BK', '0768686000042'))
         AS v(product, title, price, sku, barcode)
         JOIN catalog.store_products pr ON pr.title = v.product
ON CONFLICT (sku) DO NOTHING;

-- Extra products, mostly to have enough rows for pagination.
-- Variants are generated from the sizes array: sku = <prefix>-<size>, barcode = 20<n><size index>.

INSERT INTO catalog.store_brands (title)
VALUES ('Scott'),
       ('Santa Cruz'),
       ('Orbea'),
       ('SRAM'),
       ('Fox'),
       ('RockShox'),
       ('Continental'),
       ('Schwalbe'),
       ('POC'),
       ('Lezyne')
ON CONFLICT (title) DO NOTHING;

INSERT INTO catalog.store_categories (title, parent_id)
VALUES ('Suspension', (SELECT id FROM catalog.store_categories WHERE title = 'Components')),
       ('Tyres', (SELECT id FROM catalog.store_categories WHERE title = 'Components')),
       ('Lights', (SELECT id FROM catalog.store_categories WHERE title = 'Accessories'))
ON CONFLICT (title) DO NOTHING;

CREATE TEMPORARY TABLE demo_extra_products ON COMMIT DROP AS
SELECT *
FROM (VALUES (1, 'Scott Spark 960', 'Mountain', 'Scott', 'SCOTT-SPK960', 2799.00, ARRAY ['S', 'M', 'L', 'XL'],
              'Full-suspension cross-country bike.',
              'Integrated rear shock, 120 mm travel and SRAM SX Eagle 12-speed drivetrain.'),
             (2, 'Santa Cruz Hightower C R', 'Mountain', 'Santa Cruz', 'SC-HTC-R', 5899.00, ARRAY ['M', 'L', 'XL'],
              'Long-travel carbon trail bike.',
              'VPP suspension with 145 mm rear travel, RockShox Pike fork and lifetime frame warranty.'),
             (3, 'Orbea Occam SL H30', 'Mountain', 'Orbea', 'ORB-OCSL-H30', 3299.00, ARRAY ['S', 'M', 'L'],
              'Light and playful trail bike.',
              'Hydroformed aluminium frame, 140 mm fork and Shimano Deore 12-speed.'),
             (4, 'Trek Marlin 7', 'Mountain', 'Trek', 'TREK-MRL7', 999.00, ARRAY ['S', 'M', 'L', 'XL'],
              'Entry-level hardtail for trails.',
              'Alpha Silver aluminium frame, RockShox Judy fork and Shimano Deore 1x10.'),
             (5, 'Giant Trance X 29 2', 'Mountain', 'Giant', 'GNT-TRX29-2', 3299.00, ARRAY ['M', 'L', 'XL'],
              'Adjustable-geometry trail bike.',
              'Maestro suspension with 135 mm travel and flip-chip geometry adjustment.'),
             (6, 'Specialized Stumpjumper Comp', 'Mountain', 'Specialized', 'SPEC-SJC', 4999.00, ARRAY ['S3', 'S4', 'S5'],
              'Do-it-all carbon trail bike.',
              'FACT 11m carbon frame, SWAT downtube storage, Fox suspension front and rear.'),
             (7, 'Scott Addict RC 30', 'Road', 'Scott', 'SCOTT-ARC30', 3999.00, ARRAY ['52', '54', '56', '58'],
              'Lightweight carbon race bike.',
              'HMF carbon frame with integrated cockpit and Shimano 105 Di2.'),
             (8, 'Orbea Orca M30', 'Road', 'Orbea', 'ORB-ORCA-M30', 2799.00, ARRAY ['51', '53', '55', '57'],
              'Climbing-oriented road bike.',
              'OMR carbon frame with endurance-leaning geometry and Shimano 105 groupset.'),
             (9, 'Giant TCR Advanced 2', 'Road', 'Giant', 'GNT-TCRA2', 2199.00, ARRAY ['S', 'M', 'ML', 'L'],
              'Responsive carbon road bike.',
              'Advanced-grade composite frame, Shimano 105 and Giant tubeless wheels.'),
             (10, 'Trek Domane SL 5', 'Road', 'Trek', 'TREK-DOMSL5', 3299.00, ARRAY ['52', '54', '56', '58'],
              'Endurance road bike for long days.',
              'IsoSpeed decoupler for comfort, clearance for 38 mm tyres and Shimano 105.'),
             (11, 'Cube Attain GTC SL', 'Road', 'Cube', 'CUBE-ATGTCSL', 1999.00, ARRAY ['53', '56', '58'],
              'Comfortable carbon endurance bike.',
              'C:62 carbon frame, relaxed geometry, Shimano 105 and hydraulic disc brakes.'),
             (12, 'Specialized Diverge Comp E5', 'Gravel', 'Specialized', 'SPEC-DIVE5', 2599.00, ARRAY ['52', '54', '56', '58'],
              'Aluminium gravel bike with Future Shock.',
              'E5 aluminium frame, Future Shock 1.5 suspension and Shimano GRX 2x10.'),
             (13, 'Trek Checkpoint ALR 5', 'Gravel', 'Trek', 'TREK-CPALR5', 2099.00, ARRAY ['52', '54', '56'],
              'Gravel bike built for bikepacking.',
              'Alpha aluminium frame with plenty of mounts and Shimano GRX 2x11.'),
             (14, 'Orbea Terra H40', 'Gravel', 'Orbea', 'ORB-TER-H40', 1699.00, ARRAY ['S', 'M', 'L', 'XL'],
              'Fast and capable aluminium gravel bike.',
              'Hydroformed frame, carbon fork and Shimano GRX 1x11.'),
             (15, 'Cube Nuroad Race', 'Gravel', 'Cube', 'CUBE-NURR', 1399.00, ARRAY ['53', '56', '58', '61'],
              'Affordable gravel all-rounder.',
              'Aluminium frame, Shimano GRX drivetrain and wide 45 mm tyres.'),
             (16, 'Orbea Vector 20', 'City', 'Orbea', 'ORB-VEC20', 899.00, ARRAY ['S', 'M', 'L'],
              'Sporty fitness bike for the city.',
              'Light aluminium frame, flat bar and Shimano hydraulic disc brakes.'),
             (17, 'Giant Escape 2', 'City', 'Giant', 'GNT-ESC2', 649.00, ARRAY ['S', 'M', 'L', 'XL'],
              'Versatile hybrid for commuting.',
              'ALUXX aluminium frame, rack and fender mounts and 2x9 drivetrain.'),
             (18, 'Trek FX 3 Disc', 'City', 'Trek', 'TREK-FX3D', 1099.00, ARRAY ['S', 'M', 'L', 'XL'],
              'Fast fitness hybrid with carbon fork.',
              'Alpha Gold aluminium frame, carbon fork and Shimano 1x10 drivetrain.'),
             (19, 'Specialized Turbo Vado 4.0', 'E-Bikes', 'Specialized', 'SPEC-TVADO4', 4199.00, ARRAY ['S', 'M', 'L'],
              'Powerful urban e-bike.',
              'Specialized 2.2 motor with 90 Nm torque, 710 Wh battery and integrated lights.'),
             (20, 'Cube Stereo Hybrid 140 HPC', 'E-Bikes', 'Cube', 'CUBE-SH140', 5299.00, ARRAY ['M', 'L', 'XL'],
              'Carbon electric trail bike.',
              'Bosch Performance Line CX motor, 750 Wh battery and 140 mm travel.'),
             (21, 'Orbea Rise M20', 'E-Bikes', 'Orbea', 'ORB-RISE-M20', 6499.00, ARRAY ['S', 'M', 'L', 'XL'],
              'Lightweight e-MTB that rides natural.',
              'Shimano EP8 RS motor, 540 Wh battery and full carbon frame at under 18 kg.'),
             (22, 'Trek Allant+ 7', 'E-Bikes', 'Trek', 'TREK-ALLP7', 3499.00, ARRAY ['S', 'M', 'L'],
              'Comfortable commuter e-bike.',
              'Bosch Performance motor, 625 Wh removable battery, rack and fenders.'),
             (23, 'SRAM GX Eagle Chain', 'Drivetrain', 'SRAM', 'SRAM-GXCH', 34.95, ARRAY ['126L'],
              '12-speed chain with PowerLock.',
              'Durable chain with hollow pins and chrome-hardened rollers.'),
             (24, 'SRAM X01 Eagle Rear Derailleur', 'Drivetrain', 'SRAM', 'SRAM-X01RD', 259.00, ARRAY ['Black', 'Lunar'],
              '12-speed MTB rear derailleur.',
              'Carbon cage, X-Horizon design and Roller Bearing Clutch.'),
             (25, 'Shimano 105 R7100 Crankset', 'Drivetrain', 'Shimano', 'SHI-FCR7100', 179.00, ARRAY ['170mm', '172.5mm', '175mm'],
              '12-speed road crankset 50-34T.',
              'Hollowtech II construction for stiffness and low weight.'),
             (26, 'Shimano Ultegra R8100 Cassette', 'Drivetrain', 'Shimano', 'SHI-CSR8100', 119.00, ARRAY ['11-30T', '11-34T'],
              '12-speed road cassette.',
              'Hyperglide+ shifting with titanium large cogs.'),
             (27, 'SRAM GX Eagle Trigger Shifter', 'Drivetrain', 'SRAM', 'SRAM-GXSH', 49.95, ARRAY ['Clamp', 'MatchMaker'],
              '12-speed MTB shifter.',
              'Precise shifting with adjustable trigger position.'),
             (28, 'SRAM Code RSC Disc Brake', 'Brakes', 'SRAM', 'SRAM-CODERSC', 229.00, ARRAY ['Front', 'Rear'],
              'Powerful 4-piston enduro brake.',
              'SwingLink lever, contact-point and reach adjustment. Sold per wheel.'),
             (29, 'Shimano 105 R7170 Disc Brake', 'Brakes', 'Shimano', 'SHI-BRR7170', 189.00, ARRAY ['Front', 'Rear'],
              'Hydraulic road disc brake with Di2 lever.',
              'Flat-mount caliper with Servo Wave lever action. Sold per wheel.'),
             (30, 'SRAM Centerline Rotor', 'Brakes', 'SRAM', 'SRAM-CLROT', 39.95, ARRAY ['160mm', '180mm', '200mm'],
              '6-bolt disc brake rotor.',
              'Rounded edges and quiet, consistent braking performance.'),
             (31, 'Fox 34 Float Performance', 'Suspension', 'Fox', 'FOX-34FP', 849.00, ARRAY ['120mm', '130mm', '140mm'],
              'Lightweight 29" trail fork.',
              'GRIP damper with 3-position lever and 44 mm offset.'),
             (32, 'Fox Float DPS Performance Shock', 'Suspension', 'Fox', 'FOX-DPSP', 399.00, ARRAY ['190x45', '210x50'],
              'Air shock for trail bikes.',
              'EVOL air sleeve and 3-position compression lever.'),
             (33, 'RockShox Pike Ultimate', 'Suspension', 'RockShox', 'RS-PIKEU', 1049.00, ARRAY ['130mm', '140mm', '150mm'],
              'Benchmark trail fork.',
              'Charger 3 RC2 damper and DebonAir+ spring for a supple ride.'),
             (34, 'Continental Grand Prix 5000', 'Tyres', 'Continental', 'CONT-GP5000', 64.95, ARRAY ['700x25', '700x28', '700x32'],
              'Fast and grippy road tyre.',
              'BlackChili compound and Vectran Breaker puncture protection.'),
             (35, 'Schwalbe Nobby Nic', 'Tyres', 'Schwalbe', 'SCHW-NOBNIC', 59.90, ARRAY ['29x2.25', '29x2.40', '27.5x2.40'],
              'All-round MTB tyre.',
              'Addix SpeedGrip compound and SnakeSkin sidewall protection.'),
             (36, 'Schwalbe G-One Allround', 'Tyres', 'Schwalbe', 'SCHW-G1ALL', 54.90, ARRAY ['700x38', '700x40', '700x45'],
              'Versatile gravel tyre.',
              'Round knobs for low rolling resistance on tarmac and good grip off-road.'),
             (37, 'Continental Trail King', 'Tyres', 'Continental', 'CONT-TRK', 57.95, ARRAY ['29x2.40', '27.5x2.40'],
              'Aggressive trail tyre.',
              'ProTection casing and PureGrip compound for confident cornering.'),
             (38, 'POC Ventral Air MIPS', 'Helmets', 'POC', 'POC-VENTAIR', 249.95, ARRAY ['S', 'M', 'L'],
              'Ventilated aero road helmet.',
              'MIPS integra protection and optimised airflow channels.'),
             (39, 'Giro Manifest Spherical', 'Helmets', 'Giro', 'GIRO-MANIF', 279.95, ARRAY ['S', 'M', 'L'],
              'Trail helmet with full coverage.',
              'Spherical technology with MIPS and extended rear coverage.'),
             (40, 'Lezyne Macro Drive 1400+', 'Lights', 'Lezyne', 'LEZ-MD1400', 89.95, ARRAY ['Black', 'Silver'],
              'Bright USB-C rechargeable front light.',
              '1400 lumen output, multiple modes and up to 64 hours of runtime.'))
         AS p(n, title, category, brand, sku_prefix, price, sizes, short_description, description);

INSERT INTO catalog.store_products (title, category_id, brand_id, short_description, description)
SELECT p.title, c.id, b.id, p.short_description, p.description
FROM demo_extra_products p
         JOIN catalog.store_categories c ON c.title = p.category
         JOIN catalog.store_brands b ON b.title = p.brand
ORDER BY p.n
ON CONFLICT (title) DO NOTHING;

INSERT INTO catalog.store_product_variants (product_id, title, price, currency, sku, barcode)
SELECT pr.id,
       s.size,
       p.price,
       'EUR',
       p.sku_prefix || '-' || upper(regexp_replace(s.size, '[^A-Za-z0-9]', '', 'g')),
       '20' || lpad((p.n * 10 + s.i)::text, 11, '0')
FROM demo_extra_products p
         CROSS JOIN LATERAL unnest(p.sizes) WITH ORDINALITY AS s(size, i)
         JOIN catalog.store_products pr ON pr.title = p.title
ORDER BY p.n, s.i
ON CONFLICT (sku) DO NOTHING;

COMMIT;
