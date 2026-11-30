import 'dart:convert';
import 'dart:io';

import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:galatea_studio/src/database/daos.dart';
import 'package:galatea_studio/src/database/database.dart';
import 'package:galatea_studio/src/exchange/exporter.dart';
import 'package:galatea_studio/src/exchange/importer.dart';
import 'package:sqlite3/sqlite3.dart' as sql;

void main() {
  test('seed defaults to null, saves, clears and rejects negatives', () async {
    final db = AppDatabase.memory();
    addTearDown(db.close);
    final dao = ProjectInfoDao(db);
    await dao.init('P', '');
    expect((await dao.get())!.seed, isNull);
    await dao.setSeed(42);
    expect((await dao.get())!.seed, 42);
    await dao.setSeed(0);
    expect((await dao.get())!.seed, 0);
    await dao.setSeed(null);
    expect((await dao.get())!.seed, isNull);
    expect(() => dao.setSeed(-1), throwsArgumentError);
  });

  // project_info as it was at schema version 4 (no seed column), optionally
  // with the column the engine adds on open (storage.ensureColumns).
  Future<AppDatabase> upgraded({required bool engineAddedSeed}) async {
    final raw = sql.sqlite3.openInMemory();
    raw.execute('''
      CREATE TABLE project_info (
        id INTEGER NOT NULL CHECK (id = 1),
        name TEXT NOT NULL,
        description TEXT NOT NULL DEFAULT '',
        max_perception_radius INTEGER NOT NULL DEFAULT 0
          CHECK (max_perception_radius >= 0),
        ${engineAddedSeed ? 'seed INTEGER CHECK (seed IS NULL OR seed >= 0),' : ''}
        created_at TEXT NOT NULL DEFAULT (datetime('now')),
        updated_at TEXT NOT NULL DEFAULT (datetime('now')),
        PRIMARY KEY (id)
      );
      INSERT INTO project_info (id, name, max_perception_radius)
        VALUES (1, 'Old', 12);
      ${engineAddedSeed ? 'UPDATE project_info SET seed = 7;' : ''}
      PRAGMA user_version = 4;
    ''');
    return AppDatabase.forTesting(NativeDatabase.opened(raw));
  }

  test('v4 -> v5 adds the seed column and keeps the data', () async {
    final db = await upgraded(engineAddedSeed: false);
    addTearDown(db.close);
    final info = (await ProjectInfoDao(db).get())!;
    expect(info.name, 'Old');
    expect(info.maxPerceptionRadius, 12);
    expect(info.seed, isNull);
    await ProjectInfoDao(db).setSeed(5);
    expect((await ProjectInfoDao(db).get())!.seed, 5);
  });

  test('v4 -> v5 keeps a seed column the engine already added', () async {
    final db = await upgraded(engineAddedSeed: true);
    addTearDown(db.close);
    expect((await ProjectInfoDao(db).get())!.seed, 7);
  });

  group('JSON exchange of project settings', () {
    late Directory tmp;
    setUp(() => tmp = Directory.systemTemp.createTempSync('galatea_seed'));
    tearDown(() => tmp.deleteSync(recursive: true));

    Future<AppDatabase> project() async {
      final db = AppDatabase.memory();
      addTearDown(db.close);
      await ProjectInfoDao(db).init('P', '');
      return db;
    }

    test('round trip keeps seed and radius cap', () async {
      final a = await project();
      await ProjectInfoDao(a).setSeed(123456789012);
      await ProjectInfoDao(a).setMaxPerceptionRadius(30);
      final path = '${tmp.path}/s.json';
      await JsonExporter(a).exportProjectSettings(path);
      expect(jsonDecode(File(path).readAsStringSync())['type'],
          'project_settings');

      final b = await project();
      final r = await JsonImporter(b).importProjectSettings(path);
      expect(r.errors, isEmpty);
      final info = (await ProjectInfoDao(b).get())!;
      expect(info.seed, 123456789012);
      expect(info.maxPerceptionRadius, 30);
    });

    test('a null seed clears it; absent keys are kept', () async {
      final db = await project();
      final dao = ProjectInfoDao(db);
      await dao.setSeed(9);
      await dao.setMaxPerceptionRadius(4);
      final f = File('${tmp.path}/n.json');

      f.writeAsStringSync('{"type":"project_settings"}');
      await JsonImporter(db).importProjectSettings(f.path);
      expect((await dao.get())!.seed, 9);
      expect((await dao.get())!.maxPerceptionRadius, 4);

      f.writeAsStringSync('{"type":"project_settings","seed":null}');
      await JsonImporter(db).importProjectSettings(f.path);
      expect((await dao.get())!.seed, isNull);
      expect((await dao.get())!.maxPerceptionRadius, 4);
    });

    test('invalid values and wrong type are reported', () async {
      final db = await project();
      final dao = ProjectInfoDao(db);
      await dao.setSeed(9);
      final f = File('${tmp.path}/b.json');
      f.writeAsStringSync(
          '{"type":"project_settings","seed":-5,"max_perception_radius":-1}');
      final r = await JsonImporter(db).importProjectSettings(f.path);
      expect(r.errors, hasLength(2));
      expect((await dao.get())!.seed, 9);

      f.writeAsStringSync('{"type":"other"}');
      expect((await JsonImporter(db).importProjectSettings(f.path)).errors,
          isNotEmpty);
    });
  });
}
