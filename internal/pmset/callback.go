package pmset

import "C"

//export goAssertionsChanged
func goAssertionsChanged() {
	notifySubscriber()
}
