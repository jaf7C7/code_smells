package hall

import "fmt"

func (h *Hall) IssueKey(key int, holder string) error {
	if current, out := h.keyHolders[key]; out {
		return fmt.Errorf("key %d is already with %s", key, current)
	}
	h.keyHolders[key] = holder
	return nil
}

func (h *Hall) ReturnKey(key int) {
	delete(h.keyHolders, key)
}

func (h *Hall) KeyHolder(key int) (string, bool) {
	holder, out := h.keyHolders[key]
	return holder, out
}
