import 'package:drift/drift.dart' show Value;
import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:galatea_studio/src/database/database.dart';
import 'package:sqlite3/sqlite3.dart' as sql;

void main() {
  test('oviposition-site matrices save with engine defaults', () async {
    final db = AppDatabase.memory();
    addTearDown(db.close);
    await db.into(db.interactionOvipositionSites).insert(
          InteractionOvipositionSitesCompanion.insert(behaviorIndex: 3),
        );
    await db
        .into(db.attractivenessOvipositionSites)
        .insert(AttractivenessOvipositionSitesCompanion());
    final i = await db.select(db.interactionOvipositionSites).getSingle();
    final a = await db.select(db.attractivenessOvipositionSites).getSingle();
    expect(i.formula, '0');
    expect(i.perceiverStageId, isNull);
    expect(a.attractivenessFormula, '0');
    expect(a.radiusFormula, '5');
    await (db.update(db.attractivenessOvipositionSites))
        .write(AttractivenessOvipositionSitesCompanion(
      radiusFormula: const Value('9'),
    ));
    expect((await db.select(db.attractivenessOvipositionSites).getSingle())
        .radiusFormula, '9');
  });

  const engineTables = '''
    CREATE TABLE attractiveness_oviposition_sites (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      perceiver_stage_id INTEGER, perceiver_prototype_id INTEGER,
      attractiveness_formula TEXT NOT NULL DEFAULT '0',
      radius_formula TEXT NOT NULL DEFAULT '5');
    INSERT INTO attractiveness_oviposition_sites (radius_formula) VALUES ('7');
    CREATE TABLE interaction_oviposition_sites (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      perceiver_stage_id INTEGER, perceiver_prototype_id INTEGER,
      behavior_index INTEGER NOT NULL,
      formula TEXT NOT NULL DEFAULT '0');
  ''';

  Future<AppDatabase> upgraded(bool engineCreated) async {
    final raw = sql.sqlite3.openInMemory();
    // A real v3 project always has project_info (the v4 -> v5 step alters it).
    raw.execute(
        "CREATE TABLE project_info (id INTEGER NOT NULL PRIMARY KEY, name TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', max_perception_radius INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT (datetime('now')), updated_at TEXT NOT NULL DEFAULT (datetime('now')))");
    if (engineCreated) raw.execute(engineTables);
    raw.execute('PRAGMA user_version = 3');
    return AppDatabase.forTesting(NativeDatabase.opened(raw));
  }

  test('v3 -> v4 creates the tables when missing', () async {
    final db = await upgraded(false);
    addTearDown(db.close);
    expect(await db.select(db.interactionOvipositionSites).get(), isEmpty);
    expect(await db.select(db.attractivenessOvipositionSites).get(), isEmpty);
  });

  test('v3 -> v4 keeps tables the engine already created', () async {
    final db = await upgraded(true);
    addTearDown(db.close);
    final a = await db.select(db.attractivenessOvipositionSites).get();
    expect(a.single.radiusFormula, '7');
  });
}
