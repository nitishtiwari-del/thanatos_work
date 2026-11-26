package sanitizer

// A relsOnLinksPolicy adds the rel attribute values a policy requires to link
// tags, and preserves the values the author wrote that the policy does not skip.
type relsOnLinksPolicy struct {
	// extra are the rel values the policy adds to every link.
	extra []string
	// skip are the rel values the policy removes from the author's own list.
	skip map[string]bool
	// whenTargetPresent are the DefaultRelsOnTargetedLinks values the policy
	// adds to a link that has a target attribute.
	whenTargetPresent []string
}

var emptyRelsOnLinksPolicy = newRelsOnLinksPolicy(nil, nil)

// newRelsOnLinksPolicy returns the policy that adds the given rel values and
// skips the given ones.
func newRelsOnLinksPolicy(extra, skip []string) *relsOnLinksPolicy {
	if len(extra) == 0 && len(skip) == 0 {
		return &relsOnLinksPolicy{skip: map[string]bool{}}
	}
	skipSet := make(map[string]bool, len(skip))
	for _, value := range skip {
		skipSet[value] = true
	}
	// The order of extra is the order the values appear in the output.
	extraValues := make([]string, 0, len(extra))
	extraSet := make(map[string]bool, len(extra))
	for _, value := range extra {
		if !extraSet[value] {
			extraSet[value] = true
			extraValues = append(extraValues, value)
		}
	}
	var whenTargetPresent []string
	for _, value := range DefaultRelsOnTargetedLinks {
		if !extraSet[value] && !skipSet[value] {
			whenTargetPresent = append(whenTargetPresent, value)
		}
	}
	return &relsOnLinksPolicy{
		extra:             extraValues,
		skip:              skipSet,
		whenTargetPresent: whenTargetPresent,
	}
}

// indexOfAttributeValue returns the index of the value of the named attribute, or
// -1.
func indexOfAttributeValue(canonAttrName string, attrs []string) int {
	for i := 0; i+1 < len(attrs); i += 2 {
		if canonAttrName == attrs[i] {
			return i + 1
		}
	}
	return -1
}

func (p *relsOnLinksPolicy) Apply(elementName string, attrs []string) (string, []string, bool) {
	if indexOfAttributeValue("href", attrs) >= 0 {
		// It's a link.
		hasTarget := indexOfAttributeValue("target", attrs) >= 0
		if hasTarget || len(p.extra) != 0 {
			relIndex := indexOfAttributeValue("rel", attrs)
			var relValue string

			if relIndex < 0 && hasTarget && len(p.extra) == 0 && len(p.skip) == 0 {
				relValue = defaultRelsOnTargetedLinksString
			} else {
				var sb []byte
				present := map[string]bool{}
				if relIndex >= 0 {
					// Preserve values that are not explicitly skipped.
					rels := attrs[relIndex]
					left := 0
					n := len(rels)
					for i := 0; i <= n; i++ {
						if i == n || isHTMLSpace(rune(rels[i])) {
							if left < i {
								rel := rels[left:i]
								lowerCaseRel := toLower(rel)
								if (len(p.skip) == 0 || !p.skip[lowerCaseRel]) &&
									!present[lowerCaseRel] {
									present[lowerCaseRel] = true
									sb = append(sb, lowerCaseRel...)
									sb = append(sb, ' ')
								}
							}
							left = i + 1
						}
					}
				}
				for _, s := range p.extra {
					if !present[s] {
						sb = append(sb, s...)
						sb = append(sb, ' ')
						present[s] = true
					}
				}
				if hasTarget {
					for _, s := range p.whenTargetPresent {
						if !present[s] {
							sb = append(sb, s...)
							sb = append(sb, ' ')
							present[s] = true
						}
					}
				}
				if len(sb) == 0 {
					relValue = ""
				} else {
					// Trim the last space.
					relValue = string(sb[:len(sb)-1])
				}
			}
			if relValue == "" {
				if relIndex >= 0 {
					attrs = append(attrs[:relIndex-1], attrs[relIndex+1:]...)
				}
			} else {
				if relIndex < 0 {
					attrs = append(attrs, "rel", relValue)
				} else {
					attrs[relIndex] = relValue
				}
			}
		}
	}
	return elementName, attrs, true
}

// defaultRelsOnTargetedLinksString is DefaultRelsOnTargetedLinks joined by
// spaces.
var defaultRelsOnTargetedLinksString = "noopener noreferrer"

// elementJoinStrategy groups this policy with the other rels policies.
func (p *relsOnLinksPolicy) elementJoinStrategy() elementPolicyJoinStrategy {
	return joinRelsOnLinksPolicies{}
}

// Equal reports whether o adds and skips the same rel values.
func (p *relsOnLinksPolicy) Equal(o ElementPolicy) bool {
	other, ok := o.(*relsOnLinksPolicy)
	if !ok {
		return false
	}
	if len(p.extra) != len(other.extra) {
		return false
	}
	for i, value := range p.extra {
		if other.extra[i] != value {
			return false
		}
	}
	if len(p.skip) != len(other.skip) {
		return false
	}
	for value := range p.skip {
		if !other.skip[value] {
			return false
		}
	}
	return true
}

// joinRelsOnLinksPolicies joins rels policies by adding the extras of each and
// skipping the skips of each.
type joinRelsOnLinksPolicies struct{}

func (joinRelsOnLinksPolicies) joinElementPolicies(
	toJoin []joinableElementPolicy) joinableElementPolicy {
	var extra []string
	skip := newOrderedStringSet()
	for _, ep := range toJoin {
		p := ep.(*relsOnLinksPolicy)
		extra = append(extra, p.extra...)
		for value := range p.skip {
			skip.add(value)
		}
	}
	// The extras are added in the order the policies were joined, minus the ones
	// a skip removes.
	skipSet := map[string]bool{}
	for _, value := range skip.values() {
		skipSet[value] = true
	}
	var kept []string
	seen := map[string]bool{}
	for _, value := range extra {
		if skipSet[value] || seen[value] {
			continue
		}
		seen[value] = true
		kept = append(kept, value)
	}
	return newRelsOnLinksPolicy(kept, skip.values())
}
