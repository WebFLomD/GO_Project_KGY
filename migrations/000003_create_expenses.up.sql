CREATE TABLE expenses (
    id INT NOT NULL AUTO_INCREMENT,
    description VARCHAR(100) NOT NULL,
    amount CHAR(50) NOT NULL,
    date DATE NOT NULL DEFAULT (CURRENT_DATE),
    category_id INT NOT NULL,
    user_id INT DEFAULT NULL,

    PRIMARY KEY (id),

    INDEX category_id (category_id),
    INDEX idx_expenses_user_id (user_id),

    CONSTRAINT expenses_ibfk_1
        FOREIGN KEY (category_id)
        REFERENCES categories (id)
        ON DELETE CASCADE
        ON UPDATE CASCADE,

    CONSTRAINT fk_expenses_user
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE
        ON UPDATE CASCADE
) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COLLATE=utf8mb4_unicode_ci;