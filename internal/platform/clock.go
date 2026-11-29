package platform

import "time"

func (SystemClock) Now() time.Time { return time.Now() }
