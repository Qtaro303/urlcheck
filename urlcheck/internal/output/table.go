package output

import (
	"io"
	"strconv"
	"text/tabwriter"
	"urlcheck/internal/model"
)

func WriteTable(w io.Writer, results []model.Result) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	tw.Write([]byte("URL\tSTATUS\tOK\tTTFB\tSIZE_BYTES\tMATCH\tERROR"))

	for _, r := range results {
		status := ""
		if r.Status != 0 {
			status = strconv.Itoa(r.Status)
		}

		ok := strconv.FormatBool(r.OK)
		ttfb := strconv.FormatInt(r.TTFBMs, 10)
		size_byte := strconv.FormatInt(r.SizeBytes, 10)
		match := strconv.FormatBool(r.Match)
		errStr := r.Error

		_, _ = tw.Write([]byte(r.URL + "\t" + status + "\t" + ok + "\t" + ttfb + "\t" + size_byte + "\t" + match + "\t" + errStr))
	}

	_ = tw.Flush()
}
