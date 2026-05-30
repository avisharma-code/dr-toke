-- +goose Up

CREATE TABLE survey_counts (
    step_key     text    NOT NULL,
    option_index int     NOT NULL,
    option_text  text    NOT NULL,
    count        bigint  NOT NULL DEFAULT 0,
    PRIMARY KEY (step_key, option_index)
);

INSERT INTO survey_counts (step_key, option_index, option_text) VALUES
    ('extractType', 0, 'Full Spectrum'),
    ('extractType', 1, 'Broad Spectrum'),
    ('extractType', 2, 'CBD Isolate'),
    ('extractType', 3, 'High-THC Vijaya'),
    ('useCase',     0, 'Pain management'),
    ('useCase',     1, 'Sleep & insomnia'),
    ('useCase',     2, 'Anxiety & stress relief'),
    ('useCase',     3, 'General wellness'),
    ('useCase',     4, 'Skin conditions'),
    ('useCase',     5, 'Fitness & recovery'),
    ('priceRange',  0, 'Under ₹500'),
    ('priceRange',  1, '₹500 – ₹1,500'),
    ('priceRange',  2, '₹1,500 – ₹3,000'),
    ('priceRange',  3, '₹3,000+'),
    ('carrierOil',  0, 'Hemp seed oil'),
    ('carrierOil',  1, 'MCT / Coconut oil'),
    ('carrierOil',  2, 'Sesame oil'),
    ('carrierOil',  3, 'Olive oil'),
    ('carrierOil',  4, 'No preference');

-- +goose Down
DROP TABLE survey_counts;
