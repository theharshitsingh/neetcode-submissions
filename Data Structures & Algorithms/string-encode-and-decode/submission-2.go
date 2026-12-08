type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var result strings.Builder
	
	for _, str := range strs{

		result.WriteString(strconv.Itoa(len(str)))
		result.WriteByte('#')
		result.WriteString(str)

	}
	return result.String()

}

func (s *Solution) Decode(encoded string) []string {
	var result []string

	i:=0

	for i <len(encoded) {
		j := i

		for encoded[j] != '#'{ 	// find the separator
			j++
		}

		length, _ := strconv.Atoi(encoded[i:j]) // digits between i and '#'
		start := j + 1                     // content begins after '#'
        end := start + length                   // exclusive end

		result = append (result,encoded[start:end])

		i=end	// jump to the next record
	}
	return result

}
