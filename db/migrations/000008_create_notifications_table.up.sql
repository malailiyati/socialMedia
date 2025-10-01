CREATE TABLE public.notifications (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,  -- penerima
    type VARCHAR(20) NOT NULL,                                    -- FOLLOW | LIKE | COMMENT
    actor_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE, -- pelaku
    post_id INT REFERENCES posts(id) ON DELETE CASCADE,
    comment_id INT REFERENCES comments(id) ON DELETE CASCADE,
    is_read BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT now()
);