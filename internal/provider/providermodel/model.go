package providermodel

/*
type CommandResourceOptionType struct {
	AttrTypes map[string]attr.Type
}

func (c CommandResourceOptionType) Equal(other attr.Type) bool {
	_, ok := other.(CommandResourceOptionType)

	return ok
}

func (c CommandResourceOptionType) TerraformType(ctx context.Context) tftypes.Type {
	attributeTypes := map[string]tftypes.Type{}
	for k, v := range c.AttrTypes {
		attributeTypes[k] = v.TerraformType(ctx)
	}
	return tftypes.Object{
		AttributeTypes: attributeTypes,
	}
}

func (c CommandResourceOptionType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	if in.Type() == nil {
		return NewCommandResourceOptionValueNull(), nil
	}
	if !in.Type().Equal(o.TerraformType(ctx)) {
		return nil, fmt.Errorf("expected %s, got %s", c.TerraformType(ctx), in.Type())
	}
	if !in.IsKnown() {
		return NewCommandResourceOptionValueUnknown(), nil
	}
	if in.IsNull() {
		return NewCommandResourceOptionValueNull(), nil
	}
	attributes := map[string]attr.Value{}

	val := map[string]tftypes.Value{}
	err := in.As(&val)
	if err != nil {
		return nil, err
	}

	for k, v := range val {
		a, err := c.AttrTypes[k].ValueFromTerraform(ctx, v)
		if err != nil {
			return nil, err
		}
		attributes[k] = a
	}
	// ValueFromTerraform above on each attribute should make this safe.
	// Otherwise, this will need to do some Diagnostics to error conversion.
	return NewObjectValueMust(c.AttrTypes, attributes), nil
}

type CommandResourceOptionValue struct {
	state       attr.ValueState
	Name        string
	Description string
	Type        int64
	Required    bool
}

func NewCommandResourceOptionValueMust(attributeTypes map[string]attr.Type, attributes map[string]attr.Value) CommandResourceOptionValue {
	object, diags := NewCommandResourceOptionValue(attributeTypes, attributes)

	if diags.HasError() {
		// This could potentially be added to the diag package.
		diagsStrings := make([]string, 0, len(diags))

		for _, diagnostic := range diags {
			diagsStrings = append(diagsStrings, fmt.Sprintf(
				"%s | %s | %s",
				diagnostic.Severity(),
				diagnostic.Summary(),
				diagnostic.Detail()))
		}

		panic("ObjectValueMust received error(s): " + strings.Join(diagsStrings, "\n"))
	}

	return object
}

func NewCommandResourceOptionValue(attributeTypes map[string]attr.Type, attributes map[string]attr.Value) (basetypes.ObjectValue, diag.Diagnostics) {
	var diags diag.Diagnostics

	// Reference: https://github.com/hashicorp/terraform-plugin-framework/issues/521
	ctx := context.Background()

	for name, attributeType := range attributeTypes {
		attribute, ok := attributes[name]

		if !ok {
			diags.AddError(
				"Missing Object Attribute Value",
				"While creating a Object value, a missing attribute value was detected. "+
					"A Object must contain values for all attributes, even if null or unknown. "+
					"This is always an issue with the provider and should be reported to the provider developers.\n\n"+
					fmt.Sprintf("Object Attribute Name (%s) Expected Type: %s", name, attributeType.String()),
			)

			continue
		}

		if !attributeType.Equal(attribute.Type(ctx)) {
			diags.AddError(
				"Invalid Object Attribute Type",
				"While creating a Object value, an invalid attribute value was detected. "+
					"A Object must use a matching attribute type for the value. "+
					"This is always an issue with the provider and should be reported to the provider developers.\n\n"+
					fmt.Sprintf("Object Attribute Name (%s) Expected Type: %s\n", name, attributeType.String())+
					fmt.Sprintf("Object Attribute Name (%s) Given Type: %s", name, attribute.Type(ctx)),
			)
		}
	}

	for name := range attributes {
		_, ok := attributeTypes[name]

		if !ok {
			diags.AddError(
				"Extra Object Attribute Value",
				"While creating a Object value, an extra attribute value was detected. "+
					"A Object must not contain values beyond the expected attribute types. "+
					"This is always an issue with the provider and should be reported to the provider developers.\n\n"+
					fmt.Sprintf("Extra Object Attribute Name: %s", name),
			)
		}
	}

	if diags.HasError() {
		return NewCommandResourceOptionValueUnknown(), diags
	}

	return CommandResourceOptionValue{
		attributeTypes: attributeTypes,
		attributes:     attributes,
		state:          attr.ValueStateKnown,
	}, nil
}

func NewCommandResourceOptionValueUnknown() CommandResourceOptionValue {
	return CommandResourceOptionValue{
		state: attr.ValueStateUnknown,
	}
}

func NewCommandResourceOptionValueNull() CommandResourceOptionValue {
	return CommandResourceOptionValue{
		state: attr.ValueStateNull,
	}
}
*/
