package artifact

import (
	"bytes"
	"testing"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func TestContractFingerprintTracksOnlyCanonicalObservableFacets(t *testing.T) {
	factory := tsgo.NewFactory()
	baseline, err := ProjectContract(
		factory,
		[]tsgo.Statement{artifactTestFunction(factory, "value", nil)},
	)
	if err != nil {
		t.Fatal(err)
	}
	bodyOnly, err := ProjectContract(
		factory,
		[]tsgo.Statement{artifactTestFunction(
			factory,
			"value",
			[]tsgo.Statement{factory.ReturnStatement(
				factory.NumericLiteral("1", tsgo.TokenFlagsNone),
			)},
		)},
	)
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := ProjectContract(
		factory,
		[]tsgo.Statement{artifactTestFunction(factory, "other", nil)},
	)
	if err != nil {
		t.Fatal(err)
	}
	baselineFingerprint, baselineOK := baseline.Fingerprint()
	bodyFingerprint, bodyOK := bodyOnly.Fingerprint()
	renamedFingerprint, renamedOK := renamed.Fingerprint()
	if !baselineOK ||
		!bodyOK ||
		!renamedOK ||
		len(baselineFingerprint) != 64 ||
		baselineFingerprint != bodyFingerprint ||
		baselineFingerprint == renamedFingerprint {
		t.Fatalf(
			"fingerprints baseline=%q body=%q renamed=%q",
			baselineFingerprint,
			bodyFingerprint,
			renamedFingerprint,
		)
	}
}

func TestObservableClassContractPartitionsStaticAndInstanceFacets(t *testing.T) {
	factory := tsgo.NewFactory()
	class := artifactTestClass(factory, "one", "number")
	baseline, err := ProjectContract(factory, []tsgo.Statement{class})
	if err != nil {
		t.Fatal(err)
	}

	bodyOnly := artifactTestClass(factory, "two", "number")
	bodyContract, err := ProjectContract(
		factory,
		[]tsgo.Statement{bodyOnly},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertArtifactFacetEqual(
		t,
		baseline,
		bodyContract,
		api.ArtifactFacetConstructorSurface,
		api.ArtifactFacetInstanceTypeSurface,
		api.ArtifactFacetStaticSurface,
	)

	constructorMembers := class.Members()
	constructorMembers[0] = factory.ConstructorDeclaration(
		nil,
		nil,
		[]tsgo.ParameterDeclaration{factory.ParameterDeclaration(
			nil,
			nil,
			factory.Identifier("value"),
			nil,
			factory.KeywordTypeNode(
				tsgo.KeywordTypeSyntaxKindNumberKeyword,
			),
			nil,
		)},
		nil,
		factory.Block(nil, true),
	)
	constructorChanged := factory.ClassDeclaration(
		class.Modifiers(),
		class.Name(),
		class.TypeParameters(),
		class.HeritageClauses(),
		constructorMembers,
	)
	constructorContract, err := ProjectContract(
		factory,
		[]tsgo.Statement{constructorChanged},
	)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(
		artifactFacetBytes(baseline, api.ArtifactFacetConstructorSurface),
		artifactFacetBytes(constructorContract, api.ArtifactFacetConstructorSurface),
	) {
		t.Fatal("constructor parameter change did not change constructor surface")
	}
	assertArtifactFacetEqual(
		t,
		baseline,
		constructorContract,
		api.ArtifactFacetInstanceTypeSurface,
		api.ArtifactFacetStaticSurface,
	)

	instanceChanged := artifactTestClass(factory, "two", "string")
	instanceContract, err := ProjectContract(
		factory,
		[]tsgo.Statement{instanceChanged},
	)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(
		artifactFacetBytes(baseline, api.ArtifactFacetInstanceTypeSurface),
		artifactFacetBytes(instanceContract, api.ArtifactFacetInstanceTypeSurface),
	) {
		t.Fatal("instance field type change did not change instance surface")
	}
	assertArtifactFacetEqual(
		t,
		baseline,
		instanceContract,
		api.ArtifactFacetConstructorSurface,
		api.ArtifactFacetStaticSurface,
	)

	members := class.Members()
	members = append(members, factory.MethodDeclaration(
		[]tsgo.ModifierLike{factory.StaticKeyword()},
		nil,
		factory.Identifier("extra"),
		nil,
		nil,
		nil,
		factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindVoidKeyword),
		factory.Block(nil, true),
	))
	staticChanged := factory.ClassDeclaration(
		class.Modifiers(),
		class.Name(),
		class.TypeParameters(),
		class.HeritageClauses(),
		members,
	)
	staticContract, err := ProjectContract(
		factory,
		[]tsgo.Statement{staticChanged},
	)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(
		artifactFacetBytes(baseline, api.ArtifactFacetStaticSurface),
		artifactFacetBytes(staticContract, api.ArtifactFacetStaticSurface),
	) {
		t.Fatal("static member addition did not change static surface")
	}
	assertArtifactFacetEqual(
		t,
		baseline,
		staticContract,
		api.ArtifactFacetConstructorSurface,
		api.ArtifactFacetInstanceTypeSurface,
	)
}

func TestObservableEnumContractOwnsTypeAndValueFacets(t *testing.T) {
	factory := tsgo.NewFactory()
	makeEnum := func(name, value string) tsgo.EnumDeclaration {
		return factory.EnumDeclaration(
			[]tsgo.ModifierLike{factory.ExportKeyword()},
			factory.Identifier(name),
			[]tsgo.EnumMember{factory.EnumMember(
				factory.Identifier("$goType"),
				factory.NumericLiteral(value, tsgo.TokenFlagsNone),
			)},
		)
	}
	baseline, err := ProjectContract(
		factory,
		[]tsgo.Statement{makeEnum("Flags", "1")},
	)
	if err != nil {
		t.Fatal(err)
	}
	changed, err := ProjectContract(
		factory,
		[]tsgo.Statement{makeEnum("Flags", "2")},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, facet := range []api.ArtifactFacet{
		api.ArtifactFacetConstructorSurface,
		api.ArtifactFacetInstanceTypeSurface,
	} {
		if len(artifactFacetBytes(baseline, facet)) == 0 {
			t.Fatalf("enum facet %s is absent", facet)
		}
		if bytes.Equal(
			artifactFacetBytes(baseline, facet),
			artifactFacetBytes(changed, facet),
		) {
			t.Fatalf("enum value change did not change %s", facet)
		}
	}
}

func TestClassMemberContractSeparatesSignatureFromImplementation(t *testing.T) {
	factory := tsgo.NewFactory()
	member := func(
		parameterType tsgo.TypeNode,
		bodyValue string,
	) tsgo.MethodDeclaration {
		return factory.MethodDeclaration(
			nil,
			nil,
			factory.Identifier("Read"),
			nil,
			nil,
			[]tsgo.ParameterDeclaration{factory.ParameterDeclaration(
				nil,
				nil,
				factory.Identifier("value"),
				nil,
				parameterType,
				nil,
			)},
			factory.KeywordTypeNode(
				tsgo.KeywordTypeSyntaxKindNumberKeyword,
			),
			factory.Block(
				[]tsgo.Statement{factory.ReturnStatement(
					factory.Identifier(bodyValue),
				)},
				true,
			),
		)
	}
	numberType := factory.KeywordTypeNode(
		tsgo.KeywordTypeSyntaxKindNumberKeyword,
	)
	baseline, err := ProjectClassMemberContract(
		factory,
		[]tsgo.ClassElement{member(numberType, "first")},
	)
	if err != nil {
		t.Fatal(err)
	}
	bodyChanged, err := ProjectClassMemberContract(
		factory,
		[]tsgo.ClassElement{member(numberType, "second")},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(
		artifactFacetBytes(baseline, api.ArtifactFacetCallableSignature),
		artifactFacetBytes(bodyChanged, api.ArtifactFacetCallableSignature),
	) {
		t.Fatal("class-member body changed its callable signature")
	}
	if bytes.Equal(
		artifactFacetBytes(baseline, api.ArtifactFacetImplementation),
		artifactFacetBytes(bodyChanged, api.ArtifactFacetImplementation),
	) {
		t.Fatal("class-member body was absent from its implementation facet")
	}

	signatureChanged, err := ProjectClassMemberContract(
		factory,
		[]tsgo.ClassElement{member(
			factory.KeywordTypeNode(
				tsgo.KeywordTypeSyntaxKindStringKeyword,
			),
			"first",
		)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(
		artifactFacetBytes(baseline, api.ArtifactFacetCallableSignature),
		artifactFacetBytes(signatureChanged, api.ArtifactFacetCallableSignature),
	) {
		t.Fatal("class-member parameter type did not change its callable signature")
	}
	withSupport := func(value tsgo.TypeNode) (Contract, error) {
		return ProjectClassMemberArtifactContract(
			factory, []tsgo.ClassElement{member(numberType, "first")},
			[]tsgo.Statement{factory.TypeAliasDeclaration(
				[]tsgo.ModifierLike{factory.ExportKeyword()}, factory.Identifier("Read$implementation"), nil, value,
			)},
		)
	}
	typed, err := withSupport(factory.FunctionTypeNode(nil, member(numberType, "first").Parameters(), numberType))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(artifactFacetBytes(baseline, api.ArtifactFacetCallableSignature), artifactFacetBytes(typed, api.ArtifactFacetCallableSignature)) ||
		!bytes.Equal(artifactFacetBytes(baseline, api.ArtifactFacetImplementation), artifactFacetBytes(typed, api.ArtifactFacetImplementation)) {
		t.Fatal("erased receiver ABI belongs only to the callable signature")
	}
	if _, err := withSupport(numberType); err == nil {
		t.Fatal("accepted non-callable support type")
	}
}

func TestObservableValueContractIgnoresInitializer(t *testing.T) {
	factory := tsgo.NewFactory()
	makeStatement := func(
		targetType tsgo.TypeNode,
		initializer tsgo.Expression,
	) tsgo.VariableStatement {
		return factory.VariableStatement(
			[]tsgo.ModifierLike{factory.ExportKeyword()},
			factory.VariableDeclarationList(
				[]tsgo.VariableDeclaration{factory.VariableDeclaration(
					factory.Identifier("Value"),
					nil,
					targetType,
					initializer,
				)},
				tsgo.NodeFlagsConst,
			),
		)
	}
	numberType := factory.KeywordTypeNode(
		tsgo.KeywordTypeSyntaxKindNumberKeyword,
	)
	first, err := ProjectContract(
		factory,
		[]tsgo.Statement{makeStatement(
			numberType,
			factory.NumericLiteral("1", tsgo.TokenFlagsNone),
		)},
	)
	if err != nil {
		t.Fatal(err)
	}
	second, err := ProjectContract(
		factory,
		[]tsgo.Statement{makeStatement(
			numberType,
			factory.NumericLiteral("2", tsgo.TokenFlagsNone),
		)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(
		artifactFacetBytes(first, api.ArtifactFacetValueSurface),
		artifactFacetBytes(second, api.ArtifactFacetValueSurface),
	) {
		t.Fatal("variable initializer changed the observable value surface")
	}
	changed, err := ProjectContract(
		factory,
		[]tsgo.Statement{makeStatement(
			factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindStringKeyword),
			factory.StringLiteral("value", tsgo.TokenFlagsNone),
		)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(
		artifactFacetBytes(first, api.ArtifactFacetValueSurface),
		artifactFacetBytes(changed, api.ArtifactFacetValueSurface),
	) {
		t.Fatal("variable type change was absent from the value surface")
	}
}

func TestConstructableValueContractPartitionsConstructorAndStaticFacets(t *testing.T) {
	factory := tsgo.NewFactory()
	makeStatement := func(
		parameterType tsgo.TypeNode,
		staticResult tsgo.TypeNode,
	) tsgo.VariableStatement {
		return factory.VariableStatement(
			[]tsgo.ModifierLike{factory.ExportKeyword()},
			factory.VariableDeclarationList(
				[]tsgo.VariableDeclaration{factory.VariableDeclaration(
					factory.Identifier("Adapter"),
					nil,
					factory.TypeLiteralNode([]tsgo.TypeElement{
						factory.ConstructSignatureDeclaration(
							nil,
							[]tsgo.ParameterDeclaration{factory.ParameterDeclaration(
								nil,
								nil,
								factory.Identifier("value"),
								nil,
								parameterType,
								nil,
							)},
							factory.TypeReferenceNode(
								factory.Identifier("Instance"),
								nil,
							),
						),
						factory.MethodSignatureDeclaration(
							nil,
							factory.Identifier("is"),
							nil,
							nil,
							nil,
							staticResult,
						),
					}),
					factory.Identifier("implementation"),
				)},
				tsgo.NodeFlagsConst,
			),
		)
	}
	numberType := factory.KeywordTypeNode(
		tsgo.KeywordTypeSyntaxKindNumberKeyword,
	)
	stringType := factory.KeywordTypeNode(
		tsgo.KeywordTypeSyntaxKindStringKeyword,
	)
	booleanType := factory.KeywordTypeNode(
		tsgo.KeywordTypeSyntaxKindBooleanKeyword,
	)
	baseline, err := ProjectContract(
		factory,
		[]tsgo.Statement{makeStatement(numberType, booleanType)},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, facet := range []api.ArtifactFacet{
		api.ArtifactFacetConstructorSurface,
		api.ArtifactFacetStaticSurface,
	} {
		if !baseline.hasFacet(facet) {
			t.Fatalf("constructable value facet %s is absent", facet)
		}
	}
	constructorChanged, err := ProjectContract(
		factory,
		[]tsgo.Statement{makeStatement(stringType, booleanType)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(
		artifactFacetBytes(baseline, api.ArtifactFacetConstructorSurface),
		artifactFacetBytes(
			constructorChanged,
			api.ArtifactFacetConstructorSurface,
		),
	) {
		t.Fatal("construct signature mutation did not change constructor surface")
	}
	assertArtifactFacetEqual(
		t,
		baseline,
		constructorChanged,
		api.ArtifactFacetStaticSurface,
	)
	staticChanged, err := ProjectContract(
		factory,
		[]tsgo.Statement{makeStatement(numberType, stringType)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(
		artifactFacetBytes(baseline, api.ArtifactFacetStaticSurface),
		artifactFacetBytes(staticChanged, api.ArtifactFacetStaticSurface),
	) {
		t.Fatal("static signature mutation did not change static surface")
	}
	assertArtifactFacetEqual(
		t,
		baseline,
		staticChanged,
		api.ArtifactFacetConstructorSurface,
	)
}
