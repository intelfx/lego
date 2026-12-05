package hook

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_Launch(t *testing.T) {
	err := Launch(t.Context(), []string{"echo", "foo"}, 1*time.Second, nil)
	require.NoError(t, err)
}

func Test_Launch_errors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	testCases := []struct {
		desc     string
		argv     []string
		timeout  time.Duration
		expected string
	}{
		{
			desc:     "kill the hook",
			argv:     []string{"sleep", "5"},
			timeout:  1 * time.Second,
			expected: "hook timed out",
		},
		{
			desc:     "context timeout on Start",
			argv:     []string{"echo", "foo"},
			timeout:  1 * time.Nanosecond,
			expected: "start command: context deadline exceeded",
		},
		{
			desc:     "multiple short sleeps",
			argv:     []string{"./testdata/sleepy.sh"},
			timeout:  1 * time.Second,
			expected: "hook timed out",
		},
		{
			desc:     "long sleep",
			argv:     []string{"./testdata/sleeping_beauty.sh"},
			timeout:  1 * time.Second,
			expected: "hook timed out",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			err := Launch(t.Context(), test.argv, test.timeout, nil)
			require.EqualError(t, err, test.expected)
		})
	}
}
