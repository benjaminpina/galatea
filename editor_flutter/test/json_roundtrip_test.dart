import 'dart:io';

import 'package:drift/drift.dart' show Value, driftRuntimeOptions;
import 'package:flutter_test/flutter_test.dart';
import 'package:galatea_studio/src/database/daos.dart';
import 'package:galatea_studio/src/database/database.dart';
import 'package:galatea_studio/src/exchange/exporter.dart';
import 'package:galatea_studio/src/exchange/importer.dart';

/// Round trip of the JSON exchange: every field is set to a non-default value
/// in the source project, exported, imported into an empty project and the
/// rows compared column by column (ids excluded, since they differ).
void main() {
  driftRuntimeOptions.dontWarnAboutMultipleDatabases = true;
  late Directory tmp;
  late AppDatabase src;
  late AppDatabase dst;
  setUp(() {
    tmp = Directory.systemTemp.createTempSync('galatea_roundtrip');
    src = AppDatabase.memory();
    dst = AppDatabase.memory();
  });
  tearDown(() async {
    await src.close();
    await dst.close();
    tmp.deleteSync(recursive: true);
  });

  /// Row as a map without the surrogate keys listed in [drop].
  Map<String, Object?> clean(Map<String, dynamic> j, Set<String> drop) =>
      {for (final e in j.entries) if (!drop.contains(e.key)) e.key: e.value};

  test('substrates, compositions included', () async {
    final dao = SubstrateDao(src);
    final sand = await dao.add('Sand', 0xFF112233, false, 3);
    final clay = await dao.add('Clay', 0xFF445566, false, 1);
    final mix = await dao.add('Loam', 0xFF778899, true, 2);
    await dao.addComposition(mix, sand, 70);
    await dao.addComposition(mix, clay, 30);

    final path = '${tmp.path}/s.json';
    await JsonExporter(src).exportSubstrates(path);
    final r = await JsonImporter(dst).importSubstrates(path);
    expect(r.errors, isEmpty);
    expect(r.imported, 3);

    final subs = await SubstrateDao(dst).getAll();
    expect(
      {
        for (final s in subs)
          s.name: [s.color, s.isMixed, s.sortOrder],
      },
      {
        'Sand': [0xFF112233, false, 3],
        'Clay': [0xFF445566, false, 1],
        'Loam': [0xFF778899, true, 2],
      },
    );
    final names = {for (final s in subs) s.id: s.name};
    final loam = subs.firstWhere((s) => s.name == 'Loam');
    final comps = await SubstrateDao(dst).getCompositions(loam.id);
    expect(
      {for (final c in comps) names[c.simpleSubstrateId]: c.percentage},
      {'Sand': 70, 'Clay': 30},
    );
  });

  test('loci', () async {
    final dao = LocusDao(src);
    await dao.add(LociCompanion.insert(
      name: 'Size',
      isContinuous: const Value(true),
      dominantValue: const Value(1.5),
      recessiveValue: const Value(0.25),
      mutationRateDom: const Value(0.01),
      mutationRateRec: const Value(0.02),
      mutationRangeDom: const Value(0.3),
      mutationRangeRec: const Value(0.4),
      sortOrder: const Value(7),
    ));
    await dao.add(LociCompanion.insert(
      name: 'Spots',
      isContinuous: const Value(false),
      dominantValue: const Value(1),
      recessiveValue: const Value(0),
      mutationRateDom: const Value(0.5),
      mutationRateRec: const Value(0.6),
      mutationRangeDom: const Value(0.7),
      mutationRangeRec: const Value(0.8),
      sortOrder: const Value(2),
    ));
    final path = '${tmp.path}/l.json';
    await JsonExporter(src).exportLoci(path);
    final r = await JsonImporter(dst).importLoci(path);
    expect(r.errors, isEmpty);
    expect(r.imported, 2);
    Map<String, Map<String, Object?>> rows(List<LociData> l) =>
        {for (final x in l) x.name: clean(x.toJson(), {'id'})};
    expect(rows(await LocusDao(dst).getAll()),
        rows(await LocusDao(src).getAll()));
    // Guard against a vacuous comparison: values are not the defaults.
    expect(rows(await LocusDao(dst).getAll())['Size']!['mutationRangeRec'], 0.4);
  });

  test('prototypes with tendencies, combat and courtship matrices', () async {
    final dao = PrototypeDao(src);
    final m = await dao.add(PrototypesCompanion.insert(
      name: 'Male1',
      sex: 'M',
      color: const Value(0xFFAA0000),
      longevityFormula: const Value('900+Age'),
      refractoryCombatFormula: const Value('11'),
      refractoryCourtshipFormula: const Value('12'),
      sexRatioMalesFormula: const Value('60'),
      sexRatioFemalesFormula: const Value('40'),
      sortOrder: const Value(5),
    ));
    final f = await dao.add(PrototypesCompanion.insert(
      name: 'Fem1',
      sex: 'F',
      color: const Value(0xFF00AA00),
      sortOrder: const Value(6),
    ));
    for (var t = 0; t < 8; t++) {
      await src.into(src.prototypeTendencies).insert(
          PrototypeTendenciesCompanion.insert(
              prototypeId: m, turnIndex: t, formula: Value('${t + 2}*Age')));
    }
    await src.into(src.prototypeTendencies).insert(
        PrototypeTendenciesCompanion.insert(
            prototypeId: f, turnIndex: 3, formula: const Value('7')));
    var n = 0;
    for (final proto in [m, f]) {
      for (var a = 0; a < 2; a++) {
        for (var o = 0; o < 3; o++) {
          n++;
          await src.into(src.prototypeCombat).insert(
              PrototypeCombatCompanion.insert(
                  prototypeId: proto,
                  action: a,
                  opponentAction: o,
                  formula: Value('$n.5')));
          await src.into(src.prototypeCourtship).insert(
              PrototypeCourtshipCompanion.insert(
                  prototypeId: proto,
                  action: a,
                  opponentAction: o,
                  formula: Value('${n + 100}')));
        }
      }
    }

    var prio = 0;
    for (final proto in [m, f]) {
      for (final op in ['>', '>=', '<', '<=', '==', '!=']) {
        await src.into(src.prototypeAssignmentCriteria).insert(
            PrototypeAssignmentCriteriaCompanion.insert(
              prototypeId: proto,
              priority: Value(prio % 6 + (prio ~/ 6) * 10),
              formula: Value('Age+$prio'),
              operator: Value(op),
              threshold: Value(prio + 0.25),
            ));
        prio++;
      }
    }

    final path = '${tmp.path}/p.json';
    await JsonExporter(src).exportPrototypes(path);
    final r = await JsonImporter(dst).importPrototypes(path);
    expect(r.errors, isEmpty);
    expect(r.imported, 2);

    Future<Map<String, Object?>> dump(AppDatabase db) async {
      final protos = await PrototypeDao(db).getAll();
      final byId = {for (final p in protos) p.id: p.name};
      String key(int id) => byId[id]!;
      final out = <String, Object?>{};
      for (final p in protos) {
        out['proto/${p.name}'] = clean(p.toJson(), {'id'});
      }
      for (final t in await db.select(db.prototypeTendencies).get()) {
        out['tend/${key(t.prototypeId)}/${t.turnIndex}'] = t.formula;
      }
      for (final c in await db.select(db.prototypeCombat).get()) {
        out['combat/${key(c.prototypeId)}/${c.action}/${c.opponentAction}'] =
            c.formula;
      }
      for (final c in await db.select(db.prototypeCourtship).get()) {
        out['court/${key(c.prototypeId)}/${c.action}/${c.opponentAction}'] =
            c.formula;
      }
      for (final c in await db.select(db.prototypeAssignmentCriteria).get()) {
        out['assign/${key(c.prototypeId)}/${c.priority}'] =
            clean(c.toJson(), {'id', 'prototypeId'});
      }
      return out;
    }

    final a = await dump(src);
    final b = await dump(dst);
    expect(a.length, 2 + 9 + 12 + 12 + 12);
    expect(b, a);
  });

  test('reproduction formulas and gamete costs', () async {
    final water = await NutrientDao(src).add('Water', 0, 1);
    final food = await NutrientDao(src).add('Food', 0, 2);
    await src.into(src.reproduction).insert(ReproductionCompanion.insert(
          id: const Value(1),
          maxEggsFormula: const Value('21'),
          maxSpermPacksFormula: const Value('22'),
          packsTransferredFormula: const Value('23'),
          fractionFertilizedFormula: const Value('0.24'),
          paternityFormula: const Value('25'),
          maxStoredPacksFormula: const Value('26'),
          consumptionRateFormula: const Value('0.27'),
          eggsPerCycleFormula: const Value('28'),
          eggFractionFormula: const Value('0.29'),
          packFractionFormula: const Value('0.31'),
          spermDegradationFormula: const Value('0.32'),
        ));
    for (final c in [
      ['M', water, '3'],
      ['F', water, '4'],
      ['F', food, '6'],
    ]) {
      await src.into(src.gameteCosts).insert(GameteCostsCompanion.insert(
          sex: c[0] as String,
          nutrientId: c[1] as int,
          costFormula: Value(c[2] as String)));
    }
    // Destination: same nutrient names, different ids, no reproduction row.
    await NutrientDao(dst).add('Pad', 0, 0);
    await NutrientDao(dst).add('Food', 0, 2);
    await NutrientDao(dst).add('Water', 0, 1);

    final path = '${tmp.path}/r.json';
    await JsonExporter(src).exportReproduction(path);
    final r = await JsonImporter(dst).importReproduction(path);
    expect(r.errors, isEmpty);

    final row = await (dst.select(dst.reproduction)).getSingle();
    final expected = await (src.select(src.reproduction)).getSingle();
    expect(row.toJson(), expected.toJson());
    expect(row.spermDegradationFormula, '0.32');

    Future<Map<String, String>> costs(AppDatabase db) async {
      final names = {
        for (final n in await NutrientDao(db).getAll()) n.id: n.name,
      };
      return {
        for (final c in await db.select(db.gameteCosts).get())
          '${c.sex}/${names[c.nutrientId]}': c.costFormula,
      };
    }

    expect(await costs(dst), {'M/Water': '3', 'F/Water': '4', 'F/Food': '6'});
    expect(await costs(dst), await costs(src));
  });

  test('duplicate assignment criterion priorities are reported', () async {
    final path = '${tmp.path}/dup.json';
    File(path).writeAsStringSync('{"type":"prototype_set","prototypes":['
        '{"name":"D","sex":"M","assignment_criteria":['
        '{"priority":1,"formula":"1"},{"priority":1,"formula":"2"}]}]}');
    final r = await JsonImporter(dst).importPrototypes(path);
    expect(r.imported, 1);
    expect(r.errors, hasLength(1));
    expect(await dst.select(dst.prototypeAssignmentCriteria).get(), hasLength(1));
  });
}
