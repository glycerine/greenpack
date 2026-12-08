package msgp

type RuntimeConfig struct {

	// UnsafeZeroCopy will make strings point to the
	// original msgpack buffers. This is unsafe because
	// if the buffer changes the string will change/be
	// invalid/not protected against re-use. But for
	// processing and disposing of single messages, one-at-at-time,
	// without re-using any part of a message (or making a copy of strings explicitly with copy()
	// if you must) then we can avoid all allocations for strings.
	UnsafeZeroCopy bool

	// ZeroCopyBytes makes decoded bin ([]byte) values point into
	// the msgpack buffer instead of being copied out of it. Safe when
	// the buffer is not reused or changed afterwards (for example, one
	// freshly allocated per message); a decoded value then keeps the
	// whole buffer alive. Strings are not affected.
	ZeroCopyBytes bool
}
