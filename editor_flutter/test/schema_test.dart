import 'package:drift/drift.dart' show Value;
import 'package:flutter_test/flutter_test.dart';
import 'package:galatea_studio/src/database/daos.dart';
import 'package:galatea_studio/src/database/database.dart';

void main() {
  late AppDatabase db;
  setUp(() => db = AppDatabase.memory());
  tearDown(() => db.close());

  test('deleting a nutrient cascades to its dependent rows', () async {
    final n = await db
        .into(db.nutrients)
        .insert(NutrientsCompanion.insert(name: 'Water'));
    await db
        .into(db.feedingGains)
        .insert(FeedingGainsCompanion.insert(nutrientId: n));
    await (db.delete(db.nutrients)..where((t) => t.id.equals(n))).go();
    expect(await db.select(db.feedingGains).get(), isEmpty);
  });

  test('CHECK constraints match the engine schema', () async {
    final s = await db
        .into(db.stages)
        .insert(StagesCompanion.insert(name: 'Larva'));
    expect(
      db
          .into(db.stageTendencies)
          .insert(StageTendenciesCompanion.insert(stageId: s, turnIndex: 8)),
      throwsA(anything),
    );
    await db
        .into(db.stageTendencies)
        .insert(StageTendenciesCompanion.insert(stageId: s, turnIndex: 7));
  });

  test(
    'timestamps default to the current time, not the app start time',
    () async {
      final e = await db
          .into(db.environments)
          .insert(EnvironmentsCompanion.insert(name: 'E', width: 5, height: 5));
      final row = await (db.select(
        db.environments,
      )..where((t) => t.id.equals(e))).getSingle();
      expect(
        row.createdAt,
        matches(RegExp(r'^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$')),
      );
    },
  );

  test('an immature agent may have a stage and no prototype', () async {
    final e = await db
        .into(db.environments)
        .insert(EnvironmentsCompanion.insert(name: 'E', width: 5, height: 5));
    final st = await db
        .into(db.stages)
        .insert(StagesCompanion.insert(name: 'Larva'));
    final id = await db
        .into(db.environmentAgents)
        .insert(
          EnvironmentAgentsCompanion.insert(
            environmentId: e,
            name: 'A',
            posX: 0,
            posY: 0,
            sex: 'U',
            stageId: Value(st),
          ),
        );
    final row = await (db.select(
      db.environmentAgents,
    )..where((t) => t.id.equals(id))).getSingle();
    expect(row.prototypeId, isNull);
  });

  test('oviposition sites default to eggs that always survive', () async {
    final e = await db
        .into(db.environments)
        .insert(EnvironmentsCompanion.insert(name: 'E', width: 5, height: 5));
    await db
        .into(db.environmentOvipositionSites)
        .insert(
          EnvironmentOvipositionSitesCompanion.insert(
            environmentId: e,
            name: 'S',
            posX: 1,
            posY: 1,
          ),
        );
    final site = (await db.select(db.environmentOvipositionSites).get()).single;
    expect(site.eggSurviveFormula, '1');
    expect(site.eggDieFormula, '0');
  });

  test(
    'max perception radius defaults to 0, saves, and rejects negatives',
    () async {
      final dao = ProjectInfoDao(db);
      await dao.init('P', '');
      expect((await dao.get())!.maxPerceptionRadius, 0);
      await dao.setMaxPerceptionRadius(25);
      expect((await dao.get())!.maxPerceptionRadius, 25);
      expect(() => dao.setMaxPerceptionRadius(-1), throwsArgumentError);
      expect(
        (db.update(db.projectInfo)..where((t) => t.id.equals(1))).write(
          const ProjectInfoCompanion(maxPerceptionRadius: Value(-1)),
        ),
        throwsA(anything),
      );
    },
  );
}
