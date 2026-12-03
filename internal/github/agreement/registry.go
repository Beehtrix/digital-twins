package agreement

// allEntities is every entity compared, by domain. A new domain adds its list
// here (docs/api-agreement.md).
func allEntities() []entity {
	return append(append([]entity{}, orgEntities()...), prEntities()...)
}
