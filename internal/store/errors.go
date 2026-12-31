package store

// Invalid is a refused value. Its text is what the person can do about it.
type Invalid string

func (e Invalid) Error() string { return string(e) }

// Missing is something that is not there. Its text says what.
type Missing string

func (e Missing) Error() string { return string(e) }
