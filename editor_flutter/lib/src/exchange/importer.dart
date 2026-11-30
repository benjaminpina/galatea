import 'dart:convert';
import 'dart:io';

import 'package:drift/drift.dart';

import '../database/database.dart';
import '../database/daos.dart';
import 'models.dart';

/// Import result with counts of what was imported.
class ImportResult {
  final int imported;
  final int skipped;
  final List<String> errors;

  ImportResult({this.imported = 0, this.skipped = 0, this.errors = const []});

  @override
  String toString() =>
      'Imported: $imported, Skipped: $skipped'
      '${errors.isNotEmpty ? ", Errors: ${errors.join(", ")}" : ""}';
}

/// Size of the behavior axis for [nutrients] nutrients. Mirrors
/// `world.NumBehaviorsFor` in the engine (Move, Rest, one Feed per nutrient and
/// 12 post-feed behaviors, see `formula_variables.dart`).
int numBehaviorsFor(int nutrients) => 2 + nutrients + 12;

/// Imports simulation components from JSON files into the database.
/// Name conflicts are resolved by skipping duplicates.
class JsonImporter {
  final AppDatabase db;

  JsonImporter(this.db);

  /// Import substrates from a JSON file.
  Future<ImportResult> importSubstrates(String filePath) async {
    final json = await _readJson(filePath);
    if (json['type'] != 'substrate_set') {
      return ImportResult(
        errors: ['Invalid file type: expected substrate_set'],
      );
    }

    final data = SubstrateSetExport.fromJson(json);
    final dao = SubstrateDao(db);
    final existing = await dao.getAll();
    final existingNames = existing.map((s) => s.name).toSet();

    var imported = 0;
    var skipped = 0;

    for (final sub in data.substrates) {
      if (existingNames.contains(sub.name)) {
        skipped++;
        continue;
      }
      await dao.add(sub.name, sub.color, sub.isMixed, sub.sortOrder);
      imported++;
    }

    // Import compositions (resolve by name).
    if (data.compositions.isNotEmpty) {
      final allSubs = await dao.getAll();
      final nameToId = {for (final s in allSubs) s.name: s.id};

      for (final comp in data.compositions) {
        final mixedId = nameToId[comp.mixedName];
        final simpleId = nameToId[comp.simpleName];
        if (mixedId != null && simpleId != null) {
          await dao.addComposition(mixedId, simpleId, comp.percentage);
        }
      }
    }

    return ImportResult(imported: imported, skipped: skipped);
  }

  /// Import loci from a JSON file.
  Future<ImportResult> importLoci(String filePath) async {
    final json = await _readJson(filePath);
    if (json['type'] != 'loci_set') {
      return ImportResult(errors: ['Invalid file type: expected loci_set']);
    }

    final data = LociSetExport.fromJson(json);
    final dao = LocusDao(db);
    final existing = await dao.getAll();
    final existingNames = existing.map((l) => l.name).toSet();

    var imported = 0;
    var skipped = 0;

    for (final locus in data.loci) {
      if (existingNames.contains(locus.name)) {
        skipped++;
        continue;
      }
      await dao.add(
        LociCompanion.insert(
          name: locus.name,
          isContinuous: Value(locus.isContinuous),
          dominantValue: Value(locus.dominantValue),
          recessiveValue: Value(locus.recessiveValue),
          mutationRateDom: Value(locus.mutationRateDom),
          mutationRateRec: Value(locus.mutationRateRec),
          mutationRangeDom: Value(locus.mutationRangeDom),
          mutationRangeRec: Value(locus.mutationRangeRec),

          sortOrder: Value(locus.sortOrder),
        ),
      );
      imported++;
    }

    return ImportResult(imported: imported, skipped: skipped);
  }

  /// Import prototypes from a JSON file.
  Future<ImportResult> importPrototypes(String filePath) async {
    final json = await _readJson(filePath);
    if (json['type'] != 'prototype_set') {
      return ImportResult(
        errors: ['Invalid file type: expected prototype_set'],
      );
    }

    final data = PrototypeSetExport.fromJson(json);
    final dao = PrototypeDao(db);
    final existing = await dao.getAll();
    final existingNames = existing.map((p) => p.name).toSet();

    var imported = 0;
    var skipped = 0;
    final errors = <String>[];

    for (final proto in data.prototypes) {
      if (existingNames.contains(proto.name)) {
        skipped++;
        continue;
      }
      final protoId = await dao.add(
        PrototypesCompanion.insert(
          name: proto.name,
          sex: proto.sex,
          color: Value(proto.color),
          longevityFormula: Value(proto.longevityFormula),
          refractoryCombatFormula: Value(proto.refractoryCombatFormula),
          refractoryCourtshipFormula: Value(proto.refractoryCourtshipFormula),
          sexRatioMalesFormula: Value(proto.sexRatioMalesFormula),
          sexRatioFemalesFormula: Value(proto.sexRatioFemalesFormula),
          sortOrder: Value(proto.sortOrder),
        ),
      );
      imported++;
      for (final t in proto.tendencies) {
        if (t.turnIndex < 0 || t.turnIndex > 7) continue;
        await db
            .into(db.prototypeTendencies)
            .insert(
              PrototypeTendenciesCompanion.insert(
                prototypeId: protoId,
                turnIndex: t.turnIndex,
                formula: Value(t.formula),
              ),
            );
      }
      for (final c in proto.combat) {
        await db
            .into(db.prototypeCombat)
            .insert(
              PrototypeCombatCompanion.insert(
                prototypeId: protoId,
                action: c.action,
                opponentAction: c.opponentAction,
                formula: Value(c.formula),
              ),
            );
      }
      for (final c in proto.courtship) {
        await db
            .into(db.prototypeCourtship)
            .insert(
              PrototypeCourtshipCompanion.insert(
                prototypeId: protoId,
                action: c.action,
                opponentAction: c.opponentAction,
                formula: Value(c.formula),
              ),
            );
      }

      final seenPriorities = <int>{};
      for (final c in proto.assignmentCriteria) {
        // (prototype, priority) is unique; report repeats instead of aborting.
        if (!seenPriorities.add(c.priority)) {
          errors.add(
            'prototype ${proto.name}: duplicate assignment '
            'criterion priority ${c.priority}',
          );
          continue;
        }
        await db
            .into(db.prototypeAssignmentCriteria)
            .insert(
              PrototypeAssignmentCriteriaCompanion.insert(
                prototypeId: protoId,
                priority: Value(c.priority),
                formula: Value(c.formula),
                operator: Value(c.operator),
                threshold: Value(c.threshold),
              ),
            );
      }
    }

    return ImportResult(imported: imported, skipped: skipped, errors: errors);
  }

  /// Import the reproduction configuration. Unlike the name-keyed sets, the
  /// reproduction row is a singleton, so the imported formulas REPLACE the
  /// current ones. Gamete costs are matched to nutrients by name; costs for
  /// nutrients missing in this project are reported as errors.
  Future<ImportResult> importReproduction(String filePath) async {
    final json = await _readJson(filePath);
    if (json['type'] != 'reproduction_set') {
      return ImportResult(
        errors: ['Invalid file type: expected reproduction_set'],
      );
    }
    final data = ReproductionSetExport.fromJson(json);
    final f = data.formulas;
    final existing = await (db.select(
      db.reproduction,
    )..where((t) => t.id.equals(1))).getSingleOrNull();
    if (existing == null) {
      await db
          .into(db.reproduction)
          .insert(ReproductionCompanion.insert(id: const Value(1)));
    }
    Value<String> v(String key) =>
        f.containsKey(key) ? Value(f[key]!) : const Value.absent();
    await (db.update(db.reproduction)..where((t) => t.id.equals(1))).write(
      ReproductionCompanion(
        maxEggsFormula: v('max_eggs_formula'),
        maxSpermPacksFormula: v('max_sperm_packs_formula'),
        packsTransferredFormula: v('packs_transferred_formula'),
        fractionFertilizedFormula: v('fraction_fertilized_formula'),
        paternityFormula: v('paternity_formula'),
        maxStoredPacksFormula: v('max_stored_packs_formula'),
        consumptionRateFormula: v('consumption_rate_formula'),
        eggsPerCycleFormula: v('eggs_per_cycle_formula'),
        eggFractionFormula: v('egg_fraction_formula'),
        packFractionFormula: v('pack_fraction_formula'),
        spermDegradationFormula: v('sperm_degradation_formula'),
      ),
    );
    var imported = 1;
    final errors = <String>[];
    final nutrients = await NutrientDao(db).getAll();
    for (final c in data.gameteCosts) {
      final nut = nutrients.where((n) => n.name == c.nutrient).firstOrNull;
      if (nut == null || (c.sex != 'M' && c.sex != 'F')) {
        errors.add(
          'gamete cost ${c.sex}/${c.nutrient}: unknown nutrient or sex',
        );
        continue;
      }
      final row =
          await (db.select(db.gameteCosts)..where(
                (t) => t.sex.equals(c.sex) & t.nutrientId.equals(nut.id),
              ))
              .getSingleOrNull();
      if (row == null) {
        await db
            .into(db.gameteCosts)
            .insert(
              GameteCostsCompanion.insert(
                sex: c.sex,
                nutrientId: nut.id,
                costFormula: Value(c.costFormula),
              ),
            );
      } else {
        await (db.update(db.gameteCosts)..where((t) => t.id.equals(row.id)))
            .write(GameteCostsCompanion(costFormula: Value(c.costFormula)));
      }
      imported++;
    }
    return ImportResult(imported: imported, errors: errors);
  }

  /// Import the project settings. They are a singleton, so the values in the
  /// file REPLACE the current ones; absent keys are kept and `"seed": null`
  /// clears the seed. Invalid values are reported as errors and skipped.
  Future<ImportResult> importProjectSettings(String filePath) async {
    final json = await _readJson(filePath);
    if (json['type'] != 'project_settings') {
      return ImportResult(
        errors: ['Invalid file type: expected project_settings'],
      );
    }
    final dao = ProjectInfoDao(db);
    if (await dao.get() == null) {
      return ImportResult(errors: ['Project has no project_info row']);
    }
    var imported = 0;
    final errors = <String>[];
    if (json.containsKey('seed')) {
      final s = json['seed'];
      if (s == null || (s is int && s >= 0)) {
        await dao.setSeed(s as int?);
        imported++;
      } else {
        errors.add('seed $s: must be an integer >= 0 or null');
      }
    }
    if (json.containsKey('max_perception_radius')) {
      final r = json['max_perception_radius'];
      if (r is int && r >= 0) {
        await dao.setMaxPerceptionRadius(r);
        imported++;
      } else {
        errors.add('max_perception_radius $r: must be an integer >= 0');
      }
    }
    return ImportResult(imported: imported, errors: errors);
  }

  /// Import interaction and attractiveness matrices, resolving every reference
  /// by name. Rows are appended: a row whose key (observed element, perceiver
  /// and, for interaction matrices, behavior) already exists in the project or
  /// earlier in the file is skipped, and existing rows are never changed. Rows
  /// with an unknown reference or a `behavior_index` outside the behavior axis
  /// are reported as errors and skipped; the rest of the file is imported.
  Future<ImportResult> importInteractions(String filePath) async {
    final json = await _readJson(filePath);
    if (json['type'] != 'interaction_set') {
      return ImportResult(
        errors: ['Invalid file type: expected interaction_set'],
      );
    }
    final data = InteractionSetExport.fromJson(json);

    final nutrientList = await NutrientDao(db).getAll();
    final substrates = {
      for (final s in await SubstrateDao(db).getAll()) s.name: s.id,
    };
    final nutrients = {for (final n in nutrientList) n.name: n.id};
    final stages = {for (final s in await StageDao(db).getAll()) s.name: s.id};
    final protos = {
      for (final p in await PrototypeDao(db).getAll()) p.name: p.id,
    };
    final numBehaviors = numBehaviorsFor(nutrientList.length);

    var imported = 0;
    var skipped = 0;
    final errors = <String>[];

    /// Resolves an optional name. null is "any"; an unknown name throws.
    int? ref(Map<String, int> m, String kind, String? name) {
      if (name == null) return null;
      final id = m[name];
      if (id == null) throw FormatException('unknown $kind "$name"');
      return id;
    }

    int behavior(MatrixRowExport r) {
      final b = r.behaviorIndex;
      if (b == null) throw const FormatException('missing behavior_index');
      if (b < 0 || b >= numBehaviors) {
        throw FormatException(
          'behavior_index $b out of range 0..${numBehaviors - 1}',
        );
      }
      return b;
    }

    int need(Map<String, int> m, String kind, String? name) {
      if (name == null) throw FormatException('missing $kind');
      return ref(m, kind, name)!;
    }

    // Runs one matrix. [keyOf] resolves a row to its key (and throws on a bad
    // reference); [insert] writes it.
    Future<void> run(
      String label,
      List<MatrixRowExport> rows,
      Set<String> seen,
      List<Object?> Function(MatrixRowExport) keyOf,
      Future<void> Function(MatrixRowExport) insert,
    ) async {
      for (var i = 0; i < rows.length; i++) {
        final r = rows[i];
        try {
          final key = keyOf(r).join(',');
          if (!seen.add(key)) {
            skipped++;
            continue;
          }
          await insert(r);
          imported++;
        } on FormatException catch (e) {
          errors.add('$label[$i]: ${e.message}');
        }
      }
    }

    String k(Object? v) => '${v ?? ''}';

    // --- Substrates ---
    final subIntSeen = {
      for (final r in await db.select(db.interactionSubstrates).get())
        [
          r.substrateId,
          r.perceiverStageId,
          r.perceiverPrototypeId,
          r.behaviorIndex,
        ].map(k).join(','),
    };
    await run(
      'substrate_interaction',
      data.substrateInteraction,
      subIntSeen,
      (r) => [
        need(substrates, 'substrate', r.substrate),
        ref(stages, 'perceiver stage', r.perceiverStage),
        ref(protos, 'perceiver prototype', r.perceiverPrototype),
        behavior(r),
      ].map(k).toList(),
      (r) => db
          .into(db.interactionSubstrates)
          .insert(
            InteractionSubstratesCompanion.insert(
              substrateId: substrates[r.substrate]!,
              perceiverStageId: Value(stages[r.perceiverStage]),
              perceiverPrototypeId: Value(protos[r.perceiverPrototype]),
              behaviorIndex: r.behaviorIndex!,
              formula: Value(r.formula ?? '0'),
            ),
          ),
    );
    final subAttrSeen = {
      for (final r in await db.select(db.attractivenessSubstrates).get())
        [
          r.substrateId,
          r.perceiverStageId,
          r.perceiverPrototypeId,
        ].map(k).join(','),
    };
    await run(
      'substrate_attractiveness',
      data.substrateAttractiveness,
      subAttrSeen,
      (r) => [
        need(substrates, 'substrate', r.substrate),
        ref(stages, 'perceiver stage', r.perceiverStage),
        ref(protos, 'perceiver prototype', r.perceiverPrototype),
      ].map(k).toList(),
      (r) => db
          .into(db.attractivenessSubstrates)
          .insert(
            AttractivenessSubstratesCompanion.insert(
              substrateId: substrates[r.substrate]!,
              perceiverStageId: Value(stages[r.perceiverStage]),
              perceiverPrototypeId: Value(protos[r.perceiverPrototype]),
              attractivenessFormula: Value(r.attractivenessFormula ?? '0'),
              radiusFormula: Value(r.radiusFormula ?? '5'),
            ),
          ),
    );

    // --- Nutrient sources ---
    final srcIntSeen = {
      for (final r in await db.select(db.interactionSources).get())
        [
          r.nutrientId,
          r.perceiverStageId,
          r.perceiverPrototypeId,
          r.behaviorIndex,
        ].map(k).join(','),
    };
    await run(
      'source_interaction',
      data.sourceInteraction,
      srcIntSeen,
      (r) => [
        need(nutrients, 'nutrient', r.nutrient),
        ref(stages, 'perceiver stage', r.perceiverStage),
        ref(protos, 'perceiver prototype', r.perceiverPrototype),
        behavior(r),
      ].map(k).toList(),
      (r) => db
          .into(db.interactionSources)
          .insert(
            InteractionSourcesCompanion.insert(
              nutrientId: nutrients[r.nutrient]!,
              perceiverStageId: Value(stages[r.perceiverStage]),
              perceiverPrototypeId: Value(protos[r.perceiverPrototype]),
              behaviorIndex: r.behaviorIndex!,
              formula: Value(r.formula ?? '0'),
            ),
          ),
    );
    final srcAttrSeen = {
      for (final r in await db.select(db.attractivenessSources).get())
        [
          r.nutrientId,
          r.perceiverStageId,
          r.perceiverPrototypeId,
        ].map(k).join(','),
    };
    await run(
      'source_attractiveness',
      data.sourceAttractiveness,
      srcAttrSeen,
      (r) => [
        need(nutrients, 'nutrient', r.nutrient),
        ref(stages, 'perceiver stage', r.perceiverStage),
        ref(protos, 'perceiver prototype', r.perceiverPrototype),
      ].map(k).toList(),
      (r) => db
          .into(db.attractivenessSources)
          .insert(
            AttractivenessSourcesCompanion.insert(
              nutrientId: nutrients[r.nutrient]!,
              perceiverStageId: Value(stages[r.perceiverStage]),
              perceiverPrototypeId: Value(protos[r.perceiverPrototype]),
              attractivenessFormula: Value(r.attractivenessFormula ?? '0'),
              radiusFormula: Value(r.radiusFormula ?? '5'),
            ),
          ),
    );

    // --- Agents ---
    final agIntSeen = {
      for (final r in await db.select(db.interactionAgents).get())
        [
          r.observedStageId,
          r.observedPrototypeId,
          r.perceiverStageId,
          r.perceiverPrototypeId,
          r.behaviorIndex,
        ].map(k).join(','),
    };
    await run(
      'agent_interaction',
      data.agentInteraction,
      agIntSeen,
      (r) => [
        ref(stages, 'observed stage', r.observedStage),
        ref(protos, 'observed prototype', r.observedPrototype),
        ref(stages, 'perceiver stage', r.perceiverStage),
        ref(protos, 'perceiver prototype', r.perceiverPrototype),
        behavior(r),
      ].map(k).toList(),
      (r) => db
          .into(db.interactionAgents)
          .insert(
            InteractionAgentsCompanion.insert(
              observedStageId: Value(stages[r.observedStage]),
              observedPrototypeId: Value(protos[r.observedPrototype]),
              perceiverStageId: Value(stages[r.perceiverStage]),
              perceiverPrototypeId: Value(protos[r.perceiverPrototype]),
              behaviorIndex: r.behaviorIndex!,
              formula: Value(r.formula ?? '0'),
            ),
          ),
    );
    final agAttrSeen = {
      for (final r in await db.select(db.attractivenessAgents).get())
        [
          r.observedStageId,
          r.observedPrototypeId,
          r.perceiverStageId,
          r.perceiverPrototypeId,
        ].map(k).join(','),
    };
    await run(
      'agent_attractiveness',
      data.agentAttractiveness,
      agAttrSeen,
      (r) => [
        ref(stages, 'observed stage', r.observedStage),
        ref(protos, 'observed prototype', r.observedPrototype),
        ref(stages, 'perceiver stage', r.perceiverStage),
        ref(protos, 'perceiver prototype', r.perceiverPrototype),
      ].map(k).toList(),
      (r) => db
          .into(db.attractivenessAgents)
          .insert(
            AttractivenessAgentsCompanion.insert(
              observedStageId: Value(stages[r.observedStage]),
              observedPrototypeId: Value(protos[r.observedPrototype]),
              perceiverStageId: Value(stages[r.perceiverStage]),
              perceiverPrototypeId: Value(protos[r.perceiverPrototype]),
              attractivenessFormula: Value(r.attractivenessFormula ?? '0'),
              radiusFormula: Value(r.radiusFormula ?? '5'),
            ),
          ),
    );

    // --- Oviposition sites (no observed element) ---
    final ovIntSeen = {
      for (final r in await db.select(db.interactionOvipositionSites).get())
        [
          r.perceiverStageId,
          r.perceiverPrototypeId,
          r.behaviorIndex,
        ].map(k).join(','),
    };
    await run(
      'oviposition_interaction',
      data.ovipositionInteraction,
      ovIntSeen,
      (r) => [
        ref(stages, 'perceiver stage', r.perceiverStage),
        ref(protos, 'perceiver prototype', r.perceiverPrototype),
        behavior(r),
      ].map(k).toList(),
      (r) => db
          .into(db.interactionOvipositionSites)
          .insert(
            InteractionOvipositionSitesCompanion.insert(
              perceiverStageId: Value(stages[r.perceiverStage]),
              perceiverPrototypeId: Value(protos[r.perceiverPrototype]),
              behaviorIndex: r.behaviorIndex!,
              formula: Value(r.formula ?? '0'),
            ),
          ),
    );
    final ovAttrSeen = {
      for (final r in await db.select(db.attractivenessOvipositionSites).get())
        [r.perceiverStageId, r.perceiverPrototypeId].map(k).join(','),
    };
    await run(
      'oviposition_attractiveness',
      data.ovipositionAttractiveness,
      ovAttrSeen,
      (r) => [
        ref(stages, 'perceiver stage', r.perceiverStage),
        ref(protos, 'perceiver prototype', r.perceiverPrototype),
      ].map(k).toList(),
      (r) => db
          .into(db.attractivenessOvipositionSites)
          .insert(
            AttractivenessOvipositionSitesCompanion.insert(
              perceiverStageId: Value(stages[r.perceiverStage]),
              perceiverPrototypeId: Value(protos[r.perceiverPrototype]),
              attractivenessFormula: Value(r.attractivenessFormula ?? '0'),
              radiusFormula: Value(r.radiusFormula ?? '5'),
            ),
          ),
    );

    return ImportResult(imported: imported, skipped: skipped, errors: errors);
  }

  Future<Map<String, dynamic>> _readJson(String filePath) async {
    final content = await File(filePath).readAsString();
    return jsonDecode(content) as Map<String, dynamic>;
  }
}
