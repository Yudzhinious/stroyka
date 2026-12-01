CREATE TABLE wood_materials (
    code       TEXT PRIMARY KEY,
    name       TEXT          NOT NULL,
    ft0k_mpa   NUMERIC(6,2)  NOT NULL,
    gamma_m    NUMERIC(4,2)  NOT NULL,
    sort_order INT           NOT NULL
);

CREATE TABLE wood_kmod (
    service_class      INT          NOT NULL,
    load_duration      TEXT         NOT NULL,
    load_duration_name TEXT         NOT NULL,
    sort_order         INT          NOT NULL,
    kmod               NUMERIC(4,2) NOT NULL,
    PRIMARY KEY (service_class, load_duration)
);

INSERT INTO wood_materials (code, name, ft0k_mpa, gamma_m, sort_order) VALUES
('C14', 'C14',  8, 1.3, 1),
('C16', 'C16', 10, 1.3, 2),
('C18', 'C18', 11, 1.3, 3),
('C20', 'C20', 12, 1.3, 4),
('C22', 'C22', 13, 1.3, 5),
('C24', 'C24', 14, 1.3, 6),
('C27', 'C27', 16, 1.3, 7),
('C30', 'C30', 18, 1.3, 8);

INSERT INTO wood_kmod (service_class, load_duration, load_duration_name, sort_order, kmod)
SELECT sc.c, d.code, d.name, d.ord, CASE WHEN sc.c = 3 THEN d.k3 ELSE d.k12 END
FROM (VALUES (1), (2), (3)) AS sc(c)
CROSS JOIN (VALUES
    ('permanent', 'Постоянная',      1, 0.60, 0.50),
    ('long',      'Длительная',      2, 0.70, 0.55),
    ('medium',    'Средняя',         3, 0.80, 0.65),
    ('short',     'Кратковременная', 4, 0.90, 0.70),
    ('instant',   'Мгновенная',      5, 1.10, 0.90)
) AS d(code, name, ord, k12, k3);