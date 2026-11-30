import 'dart:convert';
import 'dart:io';

import 'package:drift/drift.dart';

import '../database/database.dart';
import '../database/daos.dart';
import 'models.dart';

/// Exports simulation components from the database to JSON files.
class JsonExporter {
  final AppDatabase db;

  JsonExporter(this.db);

  /// Export all substrates to a JSON file.
  Future<void> exportSubstrates(String filePath) async {
    final dao = SubstrateDao(db);
    final substrates = await dao.getAll();

    final exports = <SubstrateExport>[];
    final compositions = <MixedCompositionExport>[];

    for (final sub in substrates) {
      exports.add(
        SubstrateExport(
          name: sub.name,
          color: sub.color,
          isMixed: sub.isMixed,
          sortOrder: sub.sortOrder,
        ),
      );

      if (sub.isMixed) {
        final comps = await dao.getCompositions(sub.id);
        for (final comp in comps) {
          final simple = substrates
              .where((s) => s.id == comp.simpleSubstrateId)
              .firstOrNull;
          if (simple != null) {
            compositions.add(
              MixedCompositionExport(
                mixedName: sub.name,
                simpleName: simple.name,
                percentage: comp.percentage,
              ),
            );
          }
        }
      }
    }

    final export = SubstrateSetExport(
      substrates: exports,
      compositions: compositions,
    );
    await _writeJson(filePath, export.toJson());
  }

  /// Export all loci to a JSON file.
  Future<void> exportLoci(String filePath) async {
    final dao = LocusDao(db);
    final loci = await dao.getAll();

    final exports = loci
        .map(
          (l) => LocusExport(
            name: l.name,
            isContinuous: l.isContinuous,
            dominantValue: l.dominantValue,
            recessiveValue: l.recessiveValue,
            mutationRateDom: l.mutationRateDom,
            mutationRateRec: l.mutationRateRec,
            mutationRangeDom: l.mutationRangeDom,
            mutationRangeRec: l.mutationRangeRec,

            sortOrder: l.sortOrder,
          ),
        )
        .toList();

    final export = LociSetExport(loci: exports);
    await _writeJson(filePath, export.toJson());
  }

  /// Export all prototypes to a JSON file, with their movement tendencies and
  /// combat/courtship strategy matrices.
  Future<void> exportPrototypes(String filePath) async {
    final dao = PrototypeDao(db);
    final prototypes = await dao.getAll();
    final exports = <PrototypeExport>[];
    for (final p in prototypes) {
      final tendencies = await (db.select(db.prototypeTendencies)
            ..where((t) => t.prototypeId.equals(p.id))
            ..orderBy([(t) => OrderingTerm.asc(t.turnIndex)]))
          .get();
      final combat = await (db.select(db.prototypeCombat)
            ..where((t) => t.prototypeId.equals(p.id))
            ..orderBy([
              (t) => OrderingTerm.asc(t.action),
              (t) => OrderingTerm.asc(t.opponentAction),
            ]))
          .get();
      final courtship = await (db.select(db.prototypeCourtship)
            ..where((t) => t.prototypeId.equals(p.id))
            ..orderBy([
              (t) => OrderingTerm.asc(t.action),
              (t) => OrderingTerm.asc(t.opponentAction),
            ]))
          .get();
      final criteria = await (db.select(db.prototypeAssignmentCriteria)
            ..where((t) => t.prototypeId.equals(p.id))
            ..orderBy([(t) => OrderingTerm.asc(t.priority)]))
          .get();
      exports.add(
        PrototypeExport(
          name: p.name,
          sex: p.sex,
          color: p.color,
          longevityFormula: p.longevityFormula,
          refractoryCombatFormula: p.refractoryCombatFormula,
          refractoryCourtshipFormula: p.refractoryCourtshipFormula,
          sexRatioMalesFormula: p.sexRatioMalesFormula,
          sexRatioFemalesFormula: p.sexRatioFemalesFormula,
          sortOrder: p.sortOrder,
          tendencies: tendencies
              .map((t) =>
                  TendencyExport(turnIndex: t.turnIndex, formula: t.formula))
              .toList(),
          combat: combat
              .map((c) => StrategyCellExport(
                  action: c.action,
                  opponentAction: c.opponentAction,
                  formula: c.formula))
              .toList(),
          courtship: courtship
              .map((c) => StrategyCellExport(
                  action: c.action,
                  opponentAction: c.opponentAction,
                  formula: c.formula))
              .toList(),
          assignmentCriteria: criteria
              .map((c) => AssignmentCriterionExport(
                  priority: c.priority,
                  formula: c.formula,
                  operator: c.operator,
                  threshold: c.threshold))
              .toList(),
        ),
      );
    }
    final export = PrototypeSetExport(prototypes: exports);
    await _writeJson(filePath, export.toJson());
  }

  /// Export the reproduction configuration and the gamete costs (by nutrient
  /// name) to a JSON file.
  Future<void> exportReproduction(String filePath) async {
    final r = await (db.select(db.reproduction)
          ..where((t) => t.id.equals(1)))
        .getSingleOrNull();
    final d = r ?? ReproductionData(
      id: 1,
      maxEggsFormula: '10',
      maxSpermPacksFormula: '10',
      packsTransferredFormula: '1',
      fractionFertilizedFormula: '0.5',
      paternityFormula: '100',
      maxStoredPacksFormula: '5',
      consumptionRateFormula: '0.1',
      eggsPerCycleFormula: '1',
      eggFractionFormula: '0.5',
      packFractionFormula: '0.5',
      spermDegradationFormula: '0.05',
    );
    final nutrients = await NutrientDao(db).getAll();
    final costs = await db.select(db.gameteCosts).get();
    final gameteCosts = <GameteCostExport>[];
    for (final c in costs) {
      final nut = nutrients.where((n) => n.id == c.nutrientId).firstOrNull;
      if (nut == null) continue;
      gameteCosts.add(GameteCostExport(
          sex: c.sex, nutrient: nut.name, costFormula: c.costFormula));
    }
    final export = ReproductionSetExport(
      formulas: {
        'max_eggs_formula': d.maxEggsFormula,
        'max_sperm_packs_formula': d.maxSpermPacksFormula,
        'packs_transferred_formula': d.packsTransferredFormula,
        'fraction_fertilized_formula': d.fractionFertilizedFormula,
        'paternity_formula': d.paternityFormula,
        'max_stored_packs_formula': d.maxStoredPacksFormula,
        'consumption_rate_formula': d.consumptionRateFormula,
        'eggs_per_cycle_formula': d.eggsPerCycleFormula,
        'egg_fraction_formula': d.eggFractionFormula,
        'pack_fraction_formula': d.packFractionFormula,
        'sperm_degradation_formula': d.spermDegradationFormula,
      },
      gameteCosts: gameteCosts,
    );
    await _writeJson(filePath, export.toJson());
  }

  /// Export the project-wide settings (random seed, perception radius cap).
  Future<void> exportProjectSettings(String filePath) async {
    final info = await ProjectInfoDao(db).get();
    final export = ProjectSettingsExport(
      seed: info?.seed,
      maxPerceptionRadius: info?.maxPerceptionRadius ?? 0,
    );
    await _writeJson(filePath, export.toJson());
  }

  /// Export the interaction and attractiveness matrices of substrates, nutrient
  /// sources, agents and oviposition sites. References go by name; a null stage
  /// or prototype means "any".
  Future<void> exportInteractions(String filePath) async {
    final substrates = {
      for (final s in await SubstrateDao(db).getAll()) s.id: s.name,
    };
    final nutrients = {
      for (final n in await NutrientDao(db).getAll()) n.id: n.name,
    };
    final stages = {for (final s in await StageDao(db).getAll()) s.id: s.name};
    final protos = {
      for (final p in await PrototypeDao(db).getAll()) p.id: p.name,
    };
    String? st(int? id) => id == null ? null : stages[id];
    String? pr(int? id) => id == null ? null : protos[id];

    // A row whose reference no longer resolves cannot exist (foreign keys
    // cascade), so a missing name means a dangling id and the row is dropped.
    final subInt = <MatrixRowExport>[];
    for (final r in await (db.select(db.interactionSubstrates)
          ..orderBy([(t) => OrderingTerm.asc(t.id)]))
        .get()) {
      final name = substrates[r.substrateId];
      if (name == null) continue;
      subInt.add(MatrixRowExport(
        substrate: name,
        perceiverStage: st(r.perceiverStageId),
        perceiverPrototype: pr(r.perceiverPrototypeId),
        behaviorIndex: r.behaviorIndex,
        formula: r.formula,
      ));
    }
    final subAttr = <MatrixRowExport>[];
    for (final r in await (db.select(db.attractivenessSubstrates)
          ..orderBy([(t) => OrderingTerm.asc(t.id)]))
        .get()) {
      final name = substrates[r.substrateId];
      if (name == null) continue;
      subAttr.add(MatrixRowExport(
        substrate: name,
        perceiverStage: st(r.perceiverStageId),
        perceiverPrototype: pr(r.perceiverPrototypeId),
        attractivenessFormula: r.attractivenessFormula,
        radiusFormula: r.radiusFormula,
      ));
    }
    final srcInt = <MatrixRowExport>[];
    for (final r in await (db.select(db.interactionSources)
          ..orderBy([(t) => OrderingTerm.asc(t.id)]))
        .get()) {
      final name = nutrients[r.nutrientId];
      if (name == null) continue;
      srcInt.add(MatrixRowExport(
        nutrient: name,
        perceiverStage: st(r.perceiverStageId),
        perceiverPrototype: pr(r.perceiverPrototypeId),
        behaviorIndex: r.behaviorIndex,
        formula: r.formula,
      ));
    }
    final srcAttr = <MatrixRowExport>[];
    for (final r in await (db.select(db.attractivenessSources)
          ..orderBy([(t) => OrderingTerm.asc(t.id)]))
        .get()) {
      final name = nutrients[r.nutrientId];
      if (name == null) continue;
      srcAttr.add(MatrixRowExport(
        nutrient: name,
        perceiverStage: st(r.perceiverStageId),
        perceiverPrototype: pr(r.perceiverPrototypeId),
        attractivenessFormula: r.attractivenessFormula,
        radiusFormula: r.radiusFormula,
      ));
    }
    final agInt = (await (db.select(db.interactionAgents)
              ..orderBy([(t) => OrderingTerm.asc(t.id)]))
            .get())
        .map((r) => MatrixRowExport(
              observedStage: st(r.observedStageId),
              observedPrototype: pr(r.observedPrototypeId),
              perceiverStage: st(r.perceiverStageId),
              perceiverPrototype: pr(r.perceiverPrototypeId),
              behaviorIndex: r.behaviorIndex,
              formula: r.formula,
            ))
        .toList();
    final agAttr = (await (db.select(db.attractivenessAgents)
              ..orderBy([(t) => OrderingTerm.asc(t.id)]))
            .get())
        .map((r) => MatrixRowExport(
              observedStage: st(r.observedStageId),
              observedPrototype: pr(r.observedPrototypeId),
              perceiverStage: st(r.perceiverStageId),
              perceiverPrototype: pr(r.perceiverPrototypeId),
              attractivenessFormula: r.attractivenessFormula,
              radiusFormula: r.radiusFormula,
            ))
        .toList();
    final ovInt = (await (db.select(db.interactionOvipositionSites)
              ..orderBy([(t) => OrderingTerm.asc(t.id)]))
            .get())
        .map((r) => MatrixRowExport(
              perceiverStage: st(r.perceiverStageId),
              perceiverPrototype: pr(r.perceiverPrototypeId),
              behaviorIndex: r.behaviorIndex,
              formula: r.formula,
            ))
        .toList();
    final ovAttr = (await (db.select(db.attractivenessOvipositionSites)
              ..orderBy([(t) => OrderingTerm.asc(t.id)]))
            .get())
        .map((r) => MatrixRowExport(
              perceiverStage: st(r.perceiverStageId),
              perceiverPrototype: pr(r.perceiverPrototypeId),
              attractivenessFormula: r.attractivenessFormula,
              radiusFormula: r.radiusFormula,
            ))
        .toList();

    final export = InteractionSetExport(
      substrateInteraction: subInt,
      substrateAttractiveness: subAttr,
      sourceInteraction: srcInt,
      sourceAttractiveness: srcAttr,
      agentInteraction: agInt,
      agentAttractiveness: agAttr,
      ovipositionInteraction: ovInt,
      ovipositionAttractiveness: ovAttr,
    );
    await _writeJson(filePath, export.toJson());
  }

  Future<void> _writeJson(String filePath, Map<String, dynamic> data) async {
    final jsonStr = const JsonEncoder.withIndent('  ').convert(data);
    await File(filePath).writeAsString(jsonStr);
  }
}
