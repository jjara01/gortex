package languages

import (
 "testing"
 "github.com/stretchr/testify/require"
 "github.com/zzet/gortex/internal/graph"
)

func TestCppExtractor_OpenFOAMExtensions(t *testing.T) {
 e := NewCppExtractor()
 for _, ext := range []string{".C", ".H", ".cpp", ".hpp"} {
  t.Run(ext, func(t *testing.T) {
   require.Contains(t, e.Extensions(), ext)
   result, err := e.Extract("example"+ext, []byte("int example() { return 42; }"))
   require.NoError(t, err)
   require.NotEmpty(t, nodesOfKind(result.Nodes, graph.KindFunction))
  })
 }
}
