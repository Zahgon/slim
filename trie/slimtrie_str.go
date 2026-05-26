package trie

// String implements proto.Message and output human readable multiline
// representation.
//
// A node is in form of
//
//	<income-label>-><node-id>+<step>*<fanOut-count>=<value>
//
// E.g.:
//
//	000->#000+4*3
//	         001->#001+4*2
//	                  003->#004+8=0
//	                           006->#007+4=1
//	                  004->#005+1=2
//	                           006->#008+4=3
//	         002->#002+4=4
//	                  006->#006+4=5
//	                           006->#009+8=6
//	         003->#003+8=7`[1:]
//
// Since 0.4.3
func (st *SlimTrie) String() string {
	_ = "STUB: not implemented"

	// empty SlimTrie
	return ""
}

// slimTrieStringly is a wrapper that implements tree.Tree .
// It is a helper to convert SlimTrie to string.
//
// Since 0.5.1
type slimTrieStringly struct {
	st     *SlimTrie
	inners []int32
	// node, label(varbits), node
	labels map[int32]map[string]int32
}

// Child implements tree.Tree
//
// Since 0.5.1
func (s *slimTrieStringly) Child(node, branch interface{}) interface{} {
	_ = "STUB: not implemented"
	return nil
}

// Labels implements tree.Tree
//
// Since 0.5.1
func (s *slimTrieStringly) Labels(node interface{}) []interface{} {
	_ = "STUB: not implemented"
	return nil
}

// NodeID implements tree.Tree
//
// Since 0.5.1
func (s *slimTrieStringly) NodeID(node interface{}) string { _ = "STUB: not implemented"; return "" }

// LabelInfo implements tree.Tree
//
// Since 0.5.1
func (s *slimTrieStringly) LabelInfo(label interface{}) string {
	_ = "STUB: not implemented"
	return ""

	// NodeInfo implements tree.Tree
	//
	// Since 0.5.1
}

func (s *slimTrieStringly) NodeInfo(node interface{}) string { _ = "STUB: not implemented"; return "" }

// LeafVal implements tree.Tree
//
// Since 0.5.1
func (s *slimTrieStringly) LeafVal(node interface{}) (interface{}, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// stNodeID convert a interface to SlimTrie node id.
func stNodeID(node interface{}) int32 { _ = "STUB: not implemented"; return 0 }
