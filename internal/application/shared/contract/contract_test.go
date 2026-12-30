package contract

import (
	"testing"

	"github.com/bytedance/sonic"
	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
)

func TestSourceSearchInputMarshal(t *testing.T) {
	input := SourceSearchWorkerInput{
		UserId:     valobj.NewUid(),
		NotebookId: valobj.NewId(),
		Query:      "test",
	}

	s, err := sonic.Marshal(&input)
	if err != nil {
		t.Fatal(err)
	}

	t.Log(string(s))

	var output SourceSearchWorkerInput
	err = sonic.Unmarshal(s, &output)
	if err != nil {
		t.Fatal(err)
	}

	if output.UserId != input.UserId {
		t.Fail()
	}
	if output.NotebookId != input.NotebookId {
		t.Fail()
	}
}
