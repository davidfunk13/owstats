import { defineConfig } from "eslint/config";
import reactHooks from "eslint-plugin-react-hooks";
import simpleImportSort from "eslint-plugin-simple-import-sort";
import tseslint from "typescript-eslint";

const styleWrites = [
  'AssignmentExpression[left.type="MemberExpression"][left.object.type="MemberExpression"][left.object.property.name="style"]',
  'AssignmentExpression[left.type="MemberExpression"][left.property.name="style"]',
  'CallExpression[callee.property.name="setAttribute"]:matches([arguments.0.value="style"], [arguments.0.quasis.0.value.raw="style"])',
  'CallExpression > MemberExpression.arguments[property.name="style"]',
  'MemberExpression[property.name="attributeStyleMap"]',
  'CallExpression[callee.property.name="setProperty"]:not([arguments.0.value=/^--/], [arguments.0.quasis.0.value.raw=/^--/])',
];

const nameTheType = "No inline types. Name the type.";
const nameTheFunctionType = "No inline types. Give the function a named type.";
const nameTheRealType = "Name the real type.";
const noParentImports = "No ../ imports. Use @/.";
const parentPath = "/(^|\\u002F)\\.\\.(\\u002F|$)/";

const component =
  ':matches(VariableDeclaration, ExportNamedDeclaration):has(VariableDeclarator > Identifier.id > TSTypeAnnotation > TSTypeReference[typeName.name="FC"])';

const listStep = "/^(map|filter|flatMap|reduce|sort|toSorted)$/";

const syntaxRules = [
  { selector: "IfStatement[alternate]", message: "Return early." },
  {
    selector: ":matches(PropertyDefinition, VariableDeclarator)[definite=true]",
    message: "Give it a value instead of skipping the check.",
  },
  {
    selector: "FunctionDeclaration",
    message: "Use a const with a named type.",
  },
  { selector: "TSEnumDeclaration", message: "Use an as const object." },
  {
    selector: "MemberExpression[object.type='AwaitExpression']",
    message: "Await into a const first, then read from it.",
  },
  {
    selector: ":matches(ClassDeclaration, ClassExpression):not([superClass.name=/Error$/])",
    message: "Use functions. Classes are only for custom errors.",
  },
  { selector: "TSUnknownKeyword", message: nameTheRealType },
  { selector: "TSNeverKeyword", message: nameTheRealType },
  {
    selector: 'UnaryExpression[operator="typeof"]',
    message: "Narrow with a type guard or instanceof.",
  },
  {
    selector: ":not(TSTypeAliasDeclaration, TSIntersectionType) > TSTypeLiteral",
    message: nameTheType,
  },
  {
    selector:
      ':not(MethodDefinition[kind="constructor"]) > :function > :matches(Identifier, ObjectPattern, ArrayPattern, AssignmentPattern, RestElement).params[typeAnnotation]',
    message: nameTheFunctionType,
  },
  { selector: ":function[returnType]", message: nameTheFunctionType },
  {
    selector:
      ":not(TSTypeAliasDeclaration) > :matches(TSFunctionType, TSUnionType, TSTypeOperator)",
    message: nameTheType,
  },
  {
    selector: ":not(TSTypeAliasDeclaration, TSTypeOperator) > :matches(TSArrayType, TSTupleType)",
    message: nameTheType,
  },
  {
    selector: "TSSatisfiesExpression > TSTypeReference[typeArguments]",
    message: nameTheType,
  },
  {
    selector:
      "VariableDeclarator[init.type=/^(ArrowFunctionExpression|FunctionExpression)$/] > Identifier.id:not([typeAnnotation])",
    message: nameTheFunctionType,
  },
  {
    selector: `:matches(Literal[value=${parentPath}], TemplateElement[value.raw=${parentPath}])`,
    message: noParentImports,
  },
  {
    selector: "VariableDeclarator > .id > TSTypeAnnotation > :not(TSTypeReference)",
    message: nameTheType,
  },
  {
    selector:
      ":matches(CallExpression, NewExpression) > TSTypeParameterInstantiation > :not(TSTypeReference)",
    message: nameTheType,
  },
  {
    selector: "CallExpression[callee.property.name=/^(then|catch|finally)$/]",
    message: "Use async and await.",
  },
  {
    selector: "ExportDefaultDeclaration > ArrowFunctionExpression",
    message: "Name it and give it a type first, then export default.",
  },
  { selector: `${component} ~ ${component}`, message: "One component per file." },
  {
    selector:
      'JSXAttribute[name.name="key"] :not(MemberExpression) > Identifier[name=/^(i|idx|index|.+Index)$/]',
    message: "Use something that never changes, like an id.",
  },
  {
    selector:
      "ObjectExpression:has(> Property[key.name='queryFn']):not(:has(> Property[key.name='staleTime']))",
    message: "Decide how long this stays fresh: set staleTime.",
  },
  {
    selector: `${component} CallExpression[callee.property.name=${listStep}] > MemberExpression > CallExpression[callee.property.name=${listStep}]`,
    message: "No chains in a component. Name the result or move it to its own function.",
  },
  {
    selector:
      ":matches(VariableDeclarator, CallExpression[callee.property.name='each']) > ArrayExpression > ArrayExpression:has(> Literal[raw=/^[\"']/])",
    message: "Use objects with names, not bare lists.",
  },
  {
    selector: ":not(VariableDeclarator, Property) > Literal[regex]",
    message: "Give the pattern a name that says what it finds.",
  },
  {
    selector: "JSXAttribute > JSXExpressionContainer > :function",
    message: "Name the function above and pass it: onClick={handleClick}.",
  },
  { selector: "JSXAttribute[value=null]", message: "Say it in full: isOpen={true}." },
  { selector: "JSXAttribute > Literal.value", message: 'Wrap it in braces: title={"Hi"}.' },
  {
    selector: 'JSXAttribute[name.name="style"]',
    message: "No inline styles. Put them in the .scss file beside the component.",
  },
  {
    selector: `:matches(${styleWrites.join(", ")})`,
    message: "Scripts may only set custom properties. Keep the declaration in the stylesheet.",
  },
];

const mainThingIsDefault = {
  selector:
    "Program:not(:has(ExportDefaultDeclaration)):has(ExportNamedDeclaration > VariableDeclaration.declaration)",
  message: "Export the main thing as default.",
};

export default defineConfig(
  { ignores: ["dist"] },
  { linterOptions: { noInlineConfig: true } },
  ...tseslint.configs.strict,
  ...tseslint.configs.stylistic,
  reactHooks.configs.flat.recommended,
  {
    plugins: { "simple-import-sort": simpleImportSort },
    rules: {
      curly: ["error", "all"],
      eqeqeq: "error",
      "no-console": "error",
      "no-nested-ternary": "error",
      "simple-import-sort/imports": "error",
      "simple-import-sort/exports": "error",
      "react-hooks/exhaustive-deps": "error",
      "@typescript-eslint/consistent-type-definitions": ["error", "type"],
      "@typescript-eslint/consistent-type-assertions": ["error", { assertionStyle: "never" }],
      "@typescript-eslint/explicit-module-boundary-types": "error",
      "no-restricted-imports": [
        "warn",
        {
          name: "react",
          importNames: ["useEffect", "useLayoutEffect", "useInsertionEffect"],
          message: "Only for connecting to something outside React.",
        },
      ],
      "no-restricted-syntax": ["error", ...syntaxRules],
    },
  },
  {
    files: ["src/**"],
    ignores: ["src/config/**", "**/index.ts"],
    rules: {
      "no-restricted-syntax": ["error", ...syntaxRules, mainThingIsDefault],
    },
  },
  {
    files: ["**/*.{ts,tsx}"],
    languageOptions: { parserOptions: { projectService: true } },
    rules: {
      "@typescript-eslint/naming-convention": [
        "error",
        {
          selector: ["variable", "parameter", "typeProperty", "classProperty"],
          types: ["boolean"],
          prefix: ["is", "has", "can"],
          format: ["PascalCase"],
        },
        { selector: "variable", modifiers: ["destructured"], format: null },
      ],
      "@typescript-eslint/no-unsafe-argument": "error",
      "@typescript-eslint/no-unsafe-assignment": "error",
      "@typescript-eslint/no-unsafe-call": "error",
      "@typescript-eslint/no-unsafe-member-access": "error",
      "@typescript-eslint/no-unsafe-return": "error",
      "@typescript-eslint/no-floating-promises": "error",
      "@typescript-eslint/no-unnecessary-condition": "error",
    },
  },
);
