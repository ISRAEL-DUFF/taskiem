package voice

import "strings"

// commonNames are first names many people in Nigeria have. One of them
// heard is that person: it is never taken for another name that only
// sounds near it (Bassey for Bisi, Bala for Bola). A name not here is
// compared by its sound alone, so the list need not be whole.
var commonNames = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(`
		abdul abdullahi abiodun abiola ada adaeze adamu adanna ade adebayo adebola adeola adewale adunni agnes ahmed aisha ajoke akin alex ali aliyu amaka
		amara amina aminat aminu amos ayo ayodele azeez babatunde bala bashir bassey bayo benjamin bello bidemi binta blessing bode bola bolaji bolu bose
		bukola buhari bunmi busayo cate chiamaka chidera chidi chidinma chika chike chima chinedu chinelo chioma chuka chukwudi comfort dada damilola daniel
		david dayo deborah dele dimeji doyin ebere ebuka edet efe efosa ejike ekaette ekene emeka emmanuel ene ese esther etim eunice eze faith fatima
		fatimah favour femi festus folake frank funke funmi gbenga gift glory godwin grace habiba hadiza hafsat halima hassan hauwa helen henry ibrahim idris
		ife ifeanyi ifeoma ifunanya ike ikenna ikechukwu iniobong isa isaac isah ishola jamila jane janet jide jimoh joan john joseph joy judith jumoke kate
		kabiru kehinde kelechi kemi kenneth kola kolade kunle ladi lara lekan leke lola lucky mariam martha mary maryam matthew mercy mfon michael miriam
		mohammed moses mustapha musa nafisat ngozi nkechi nnamdi nneka nneoma nnenna nonso obi obinna oche ogechi okon oluchi ope osagie osaze oye patience
		patrick paul peace peter philip precious rasheed rebecca remi rita rose ruth sade sadiq salisu sam samson samuel sani sarah sarat segun sesan seun
		shade shehu shina shola simi simon sola solomon stella stephen sule sunday suleiman tayo temi temitope titi tobi tola tolu tope toyin tunde uche
		uchenna udo ugo ugochi uju umar usman victor victoria wale wande wasiu yahaya yemi yetunde yinka yomi yusuf zainab zara zubairu`) {
		m[n] = true
	}
	return m
}()

// otherPerson reports whether heard is a name people have, and name is not
// another way to write it: "Shola" and "Sola" are one, "Shola" and "Tola"
// are two.
func otherPerson(heard, name string) bool {
	h, n := strings.ToLower(strings.TrimSpace(heard)), strings.ToLower(strings.TrimSpace(name))
	return commonNames[h] && oneSpelling(h) != oneSpelling(n)
}

// oneSpelling is a name without what its spellings differ by: an h, a
// letter doubled, marks.
func oneSpelling(s string) string {
	var b strings.Builder
	last := rune(0)
	for _, r := range plainLetters(s) {
		if r == 'h' || r == last {
			continue
		}
		b.WriteRune(r)
		last = r
	}
	return b.String()
}
