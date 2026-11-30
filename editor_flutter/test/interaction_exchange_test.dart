import 'dart:convert';
import 'dart:io';

import 'package:drift/drift.dart' show Value, Variable, driftRuntimeOptions;
import 'package:flutter_test/flutter_test.dart';
import 'package:galatea_studio/src/database/daos.dart';
import 'package:galatea_studio/src/database/database.dart';
import 'package:galatea_studio/src/exchange/exporter.dart';
import 'package:galatea_studio/src/exchange/importer.dart';

/// Adds one substrate, [nutrients] nutrients, a stage and two prototypes.
/// [pad] extra rows are inserted first so ids differ between two projects that
/// share the same names.
Future<AppDatabase> project({int pad = 0, int nutrients = 2}) async {
  final db = AppDatabase.memory();
  for (var i = 0; i < pad; i++) {
    await SubstrateDao(db).add('pad$i', 0, false, 0);
    await NutrientDao(db).add('padN$i', 0, 0);
    await db.into(db.stages).insert(StagesCompanion.insert(name: 'padS$i'));
    await db.into(db.prototypes).insert(
        PrototypesCompanion.insert(name: 'padP$i', sex: 'M'));
  }
  await SubstrateDao(db).add('Soil', 0, false, 100);
  for (var i = 0; i < nutrients; i++) {
    await NutrientDao(db).add(i == 0 ? 'Water' : 'Food$i', 0, 100 + i);
  }
  await db.into(db.stages).insert(StagesCompanion.insert(name: 'Adult'));
  await db
      .into(db.prototypes)
      .insert(PrototypesCompanion.insert(name: 'Male1', sex: 'M'));
  await db
      .into(db.prototypes)
      .insert(PrototypesCompanion.insert(name: 'Fem1', sex: 'F'));
  return db;
}

Future<int> idOf(AppDatabase db, String table, String name) async {
  final r = await db
      .customSelect('SELECT id FROM $table WHERE name = ?',
          variables: [Variable.withString(name)])
      .getSingle();
  return r.read<int>('id');
}

Future<void> populate(AppDatabase db) async {
  final soil = await idOf(db, 'substrates', 'Soil');
  final water = await idOf(db, 'nutrients', 'Water');
  final adult = await idOf(db, 'stages', 'Adult');
  final male = await idOf(db, 'prototypes', 'Male1');
  final fem = await idOf(db, 'prototypes', 'Fem1');
  await db.into(db.interactionSubstrates).insert(
      InteractionSubstratesCompanion.insert(
          substrateId: soil,
          perceiverStageId: Value(adult),
          behaviorIndex: 1,
          formula: const Value('2')));
  await db.into(db.attractivenessSubstrates).insert(
      AttractivenessSubstratesCompanion.insert(
          substrateId: soil,
          perceiverPrototypeId: Value(male),
          attractivenessFormula: const Value('3'),
          radiusFormula: const Value('4')));
  await db.into(db.interactionSources).insert(
      InteractionSourcesCompanion.insert(
          nutrientId: water, behaviorIndex: 3, formula: const Value('5')));
  await db.into(db.attractivenessSources).insert(
      AttractivenessSourcesCompanion.insert(
          nutrientId: water,
          attractivenessFormula: const Value('6'),
          radiusFormula: const Value('7')));
  await db.into(db.interactionAgents).insert(InteractionAgentsCompanion.insert(
      observedPrototypeId: Value(fem),
      perceiverStageId: Value(adult),
      behaviorIndex: 8,
      formula: const Value('9')));
  await db.into(db.attractivenessAgents).insert(
      AttractivenessAgentsCompanion.insert(
          observedStageId: Value(adult),
          perceiverPrototypeId: Value(male),
          attractivenessFormula: const Value('10'),
          radiusFormula: const Value('11')));
  await db.into(db.interactionOvipositionSites).insert(
      InteractionOvipositionSitesCompanion.insert(
          perceiverPrototypeId: Value(fem),
          behaviorIndex: 9,
          formula: const Value('12')));
  await db.into(db.attractivenessOvipositionSites).insert(
      AttractivenessOvipositionSitesCompanion.insert(
          perceiverStageId: Value(adult),
          attractivenessFormula: const Value('13'),
          radiusFormula: const Value('14')));
}

void main() {
  // Two in-memory projects are opened on purpose (they do not share storage).
  driftRuntimeOptions.dontWarnAboutMultipleDatabases = true;
  late Directory tmp;
  setUp(() => tmp = Directory.systemTemp.createTempSync('interactions'));
  tearDown(() => tmp.deleteSync(recursive: true));

  Future<String> export(AppDatabase db, String name) async {
    final path = '${tmp.path}/$name.json';
    await JsonExporter(db).exportInteractions(path);
    return path;
  }

  Future<Map<String, dynamic>> readJson(String path) async =>
      jsonDecode(await File(path).readAsString()) as Map<String, dynamic>;

  test('export then import into a project with other ids reproduces the matrices',
      () async {
    final a = await project();
    addTearDown(a.close);
    await populate(a);
    final fileA = await export(a, 'a');
    final jsonA = await readJson(fileA);
    expect(jsonA['type'], 'interaction_set');
    // "Any" is an explicit null; references are names.
    final row = (jsonA['substrate_interaction'] as List).single as Map;
    expect(row['substrate'], 'Soil');
    expect(row['perceiver_stage'], 'Adult');
    expect(row['perceiver_prototype'], isNull);
    expect(row.containsKey('perceiver_prototype'), isTrue);

    final b = await project(pad: 3);
    addTearDown(b.close);
    final res = await JsonImporter(b).importInteractions(fileA);
    expect(res.errors, isEmpty);
    expect(res.imported, 8);
    expect(res.skipped, 0);

    // Same names, different ids, same exported document.
    expect(await readJson(await export(b, 'b')), jsonA);
    final stored = await b.select(b.interactionOvipositionSites).getSingle();
    expect(stored.perceiverPrototypeId, await idOf(b, 'prototypes', 'Fem1'));
    expect(stored.behaviorIndex, 9);
    expect(stored.formula, '12');

    // Importing again appends nothing.
    final again = await JsonImporter(b).importInteractions(fileA);
    expect(again.imported, 0);
    expect(again.skipped, 8);
    expect(await readJson(await export(b, 'b2')), jsonA);
  });

  test('unknown references and bad behavior_index are errors, not aborts',
      () async {
    final db = await project(); // 2 nutrients
    addTearDown(db.close);
    final max = numBehaviorsFor(2);
    expect(max, 2 + 2 + 12);
    String row(String extra) =>
        '{"substrate":"Soil","perceiver_stage":null,"perceiver_prototype":null$extra}';
    final body = {
      'type': 'interaction_set',
      'substrate_interaction': [
        jsonDecode(
            '{"substrate":"Nope","perceiver_stage":null,"perceiver_prototype":null,"behavior_index":0}'),
        jsonDecode(
            '{"substrate":"Soil","perceiver_stage":"NoStage","perceiver_prototype":null,"behavior_index":0}'),
        jsonDecode(
            '{"substrate":"Soil","perceiver_stage":null,"perceiver_prototype":"NoProto","behavior_index":0}'),
        jsonDecode(row(',"behavior_index":$max')),
        jsonDecode(row(',"behavior_index":-1')),
        jsonDecode(row('')),
        jsonDecode(row(',"behavior_index":${max - 1},"formula":"ok"')),
      ],
      'source_attractiveness': [
        jsonDecode(
            '{"nutrient":"Gone","perceiver_stage":null,"perceiver_prototype":null}'),
      ],
      'agent_interaction': [
        jsonDecode(
            '{"observed_stage":"Ghost","perceiver_stage":null,"perceiver_prototype":null,"behavior_index":0}'),
      ],
      'oviposition_attractiveness': [
        jsonDecode('{"perceiver_stage":null,"perceiver_prototype":null}'),
      ],
    };
    final path = '${tmp.path}/bad.json';
    await File(path).writeAsString(jsonEncode(body));
    final res = await JsonImporter(db).importInteractions(path);
    expect(res.errors, hasLength(8));
    expect(res.errors.first, contains('unknown substrate "Nope"'));
    expect(res.imported, 2); // the last substrate row and the site row
    final sub = await db.select(db.interactionSubstrates).getSingle();
    expect(sub.formula, 'ok');
    expect(sub.behaviorIndex, max - 1);
    final site =
        await db.select(db.attractivenessOvipositionSites).getSingle();
    expect(site.attractivenessFormula, '0');
    expect(site.radiusFormula, '5');

    final wrong = '${tmp.path}/wrong.json';
    await File(wrong).writeAsString('{"type":"other"}');
    expect((await JsonImporter(db).importInteractions(wrong)).errors,
        isNotEmpty);
  });
}
