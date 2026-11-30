/// JSON exchange models for sharing simulation components between projects.
/// All models include a schema_version field for forward compatibility.
library;

const int currentSchemaVersion = 1;

/// Exported substrate set (simple + mixed).
class SubstrateSetExport {
  final int schemaVersion;
  final List<SubstrateExport> substrates;
  final List<MixedCompositionExport> compositions;

  SubstrateSetExport({
    this.schemaVersion = currentSchemaVersion,
    required this.substrates,
    this.compositions = const [],
  });

  Map<String, dynamic> toJson() => {
        'schema_version': schemaVersion,
        'type': 'substrate_set',
        'substrates': substrates.map((s) => s.toJson()).toList(),
        'compositions': compositions.map((c) => c.toJson()).toList(),
      };

  factory SubstrateSetExport.fromJson(Map<String, dynamic> json) {
    return SubstrateSetExport(
      schemaVersion: json['schema_version'] as int? ?? 1,
      substrates: (json['substrates'] as List)
          .map((s) => SubstrateExport.fromJson(s as Map<String, dynamic>))
          .toList(),
      compositions: (json['compositions'] as List?)
              ?.map((c) => MixedCompositionExport.fromJson(c as Map<String, dynamic>))
              .toList() ??
          [],
    );
  }
}

class SubstrateExport {
  final String name;
  final int color;
  final bool isMixed;
  final int sortOrder;

  SubstrateExport({required this.name, required this.color, this.isMixed = false, this.sortOrder = 0});

  Map<String, dynamic> toJson() => {'name': name, 'color': color, 'is_mixed': isMixed, 'sort_order': sortOrder};

  factory SubstrateExport.fromJson(Map<String, dynamic> json) => SubstrateExport(
        name: json['name'] as String,
        color: json['color'] as int,
        isMixed: json['is_mixed'] as bool? ?? false,
        sortOrder: json['sort_order'] as int? ?? 0,
      );
}

class MixedCompositionExport {
  final String mixedName;
  final String simpleName;
  final int percentage;

  MixedCompositionExport({required this.mixedName, required this.simpleName, required this.percentage});

  Map<String, dynamic> toJson() => {'mixed_name': mixedName, 'simple_name': simpleName, 'percentage': percentage};

  factory MixedCompositionExport.fromJson(Map<String, dynamic> json) => MixedCompositionExport(
        mixedName: json['mixed_name'] as String,
        simpleName: json['simple_name'] as String,
        percentage: json['percentage'] as int,
      );
}

/// Exported loci set.
class LociSetExport {
  final int schemaVersion;
  final List<LocusExport> loci;

  LociSetExport({this.schemaVersion = currentSchemaVersion, required this.loci});

  Map<String, dynamic> toJson() => {
        'schema_version': schemaVersion,
        'type': 'loci_set',
        'loci': loci.map((l) => l.toJson()).toList(),
      };

  factory LociSetExport.fromJson(Map<String, dynamic> json) => LociSetExport(
        schemaVersion: json['schema_version'] as int? ?? 1,
        loci: (json['loci'] as List).map((l) => LocusExport.fromJson(l as Map<String, dynamic>)).toList(),
      );
}

class LocusExport {
  final String name;
  final bool isContinuous;
  final double dominantValue;
  final double recessiveValue;
  final double mutationRateDom;
  final double mutationRateRec;
  final double mutationRangeDom;
  final double mutationRangeRec;
  final String defaultExpression;
  final int sortOrder;

  LocusExport({
    required this.name,
    this.isContinuous = true,
    this.dominantValue = 1.0,
    this.recessiveValue = 0.5,
    this.mutationRateDom = 0.01,
    this.mutationRateRec = 0.01,
    this.mutationRangeDom = 0.1,
    this.mutationRangeRec = 0.1,
    this.defaultExpression = '0',
    this.sortOrder = 0,
  });

  Map<String, dynamic> toJson() => {
        'name': name,
        'is_continuous': isContinuous,
        'dominant_value': dominantValue,
        'recessive_value': recessiveValue,
        'mutation_rate_dom': mutationRateDom,
        'mutation_rate_rec': mutationRateRec,
        'mutation_range_dom': mutationRangeDom,
        'mutation_range_rec': mutationRangeRec,
        'default_expression': defaultExpression,
        'sort_order': sortOrder,
      };

  factory LocusExport.fromJson(Map<String, dynamic> json) => LocusExport(
        name: json['name'] as String,
        isContinuous: json['is_continuous'] as bool? ?? true,
        dominantValue: (json['dominant_value'] as num?)?.toDouble() ?? 1.0,
        recessiveValue: (json['recessive_value'] as num?)?.toDouble() ?? 0.5,
        mutationRateDom: (json['mutation_rate_dom'] as num?)?.toDouble() ?? 0.01,
        mutationRateRec: (json['mutation_rate_rec'] as num?)?.toDouble() ?? 0.01,
        mutationRangeDom: (json['mutation_range_dom'] as num?)?.toDouble() ?? 0.1,
        mutationRangeRec: (json['mutation_range_rec'] as num?)?.toDouble() ?? 0.1,
        defaultExpression: json['default_expression'] as String? ?? '0',
        sortOrder: json['sort_order'] as int? ?? 0,
      );
}

/// Exported prototype set.
class PrototypeSetExport {
  final int schemaVersion;
  final List<PrototypeExport> prototypes;

  PrototypeSetExport({this.schemaVersion = currentSchemaVersion, required this.prototypes});

  Map<String, dynamic> toJson() => {
        'schema_version': schemaVersion,
        'type': 'prototype_set',
        'prototypes': prototypes.map((p) => p.toJson()).toList(),
      };

  factory PrototypeSetExport.fromJson(Map<String, dynamic> json) => PrototypeSetExport(
        schemaVersion: json['schema_version'] as int? ?? 1,
        prototypes:
            (json['prototypes'] as List).map((p) => PrototypeExport.fromJson(p as Map<String, dynamic>)).toList(),
      );
}

/// A formula in a prototype's relative-turn tendency table (turn_index 0..7).
class TendencyExport {
  final int turnIndex;
  final String formula;
  TendencyExport({required this.turnIndex, required this.formula});

  Map<String, dynamic> toJson() => {'turn_index': turnIndex, 'formula': formula};

  factory TendencyExport.fromJson(Map<String, dynamic> json) => TendencyExport(
        turnIndex: json['turn_index'] as int,
        formula: json['formula'] as String? ?? '1',
      );
}

/// One cell of a combat or courtship strategy matrix (action x opponent_action).
class StrategyCellExport {
  final int action;
  final int opponentAction;
  final String formula;
  StrategyCellExport({
    required this.action,
    required this.opponentAction,
    required this.formula,
  });

  Map<String, dynamic> toJson() => {
        'action': action,
        'opponent_action': opponentAction,
        'formula': formula,
      };

  factory StrategyCellExport.fromJson(Map<String, dynamic> json) =>
      StrategyCellExport(
        action: json['action'] as int,
        opponentAction: json['opponent_action'] as int,
        formula: json['formula'] as String? ?? '1',
      );
}

List<T> _list<T>(Object? raw, T Function(Map<String, dynamic>) f) =>
    raw == null
        ? <T>[]
        : (raw as List).map((e) => f(e as Map<String, dynamic>)).toList();

class PrototypeExport {
  final String name;
  final String sex;
  final int color;
  final String longevityFormula;
  final String refractoryCombatFormula;
  final String refractoryCourtshipFormula;
  final String sexRatioMalesFormula;
  final String sexRatioFemalesFormula;
  final int sortOrder;
  // Optional: files written before item 22 do not have them.
  final List<TendencyExport> tendencies;
  final List<StrategyCellExport> combat;
  final List<StrategyCellExport> courtship;
  // Optional: files written before item 45 do not have it.
  final List<AssignmentCriterionExport> assignmentCriteria;

  PrototypeExport({
    required this.name,
    required this.sex,
    this.color = 0,
    this.longevityFormula = '1000',
    this.refractoryCombatFormula = '10',
    this.refractoryCourtshipFormula = '10',
    this.sexRatioMalesFormula = '50',
    this.sexRatioFemalesFormula = '50',
    this.sortOrder = 0,
    this.tendencies = const [],
    this.combat = const [],
    this.courtship = const [],
    this.assignmentCriteria = const [],
  });

  Map<String, dynamic> toJson() => {
        'name': name,
        'sex': sex,
        'color': color,
        'longevity_formula': longevityFormula,
        'refractory_combat_formula': refractoryCombatFormula,
        'refractory_courtship_formula': refractoryCourtshipFormula,
        'sex_ratio_males_formula': sexRatioMalesFormula,
        'sex_ratio_females_formula': sexRatioFemalesFormula,
        'sort_order': sortOrder,
        'tendencies': tendencies.map((t) => t.toJson()).toList(),
        'combat': combat.map((c) => c.toJson()).toList(),
        'courtship': courtship.map((c) => c.toJson()).toList(),
        'assignment_criteria':
            assignmentCriteria.map((c) => c.toJson()).toList(),
      };

  factory PrototypeExport.fromJson(Map<String, dynamic> json) => PrototypeExport(
        name: json['name'] as String,
        sex: json['sex'] as String,
        color: json['color'] as int? ?? 0,
        longevityFormula: json['longevity_formula'] as String? ?? '1000',
        refractoryCombatFormula: json['refractory_combat_formula'] as String? ?? '10',
        refractoryCourtshipFormula: json['refractory_courtship_formula'] as String? ?? '10',
        sexRatioMalesFormula: json['sex_ratio_males_formula'] as String? ?? '50',
        sexRatioFemalesFormula: json['sex_ratio_females_formula'] as String? ?? '50',
        sortOrder: json['sort_order'] as int? ?? 0,
        tendencies: _list(json['tendencies'], TendencyExport.fromJson),
        combat: _list(json['combat'], StrategyCellExport.fromJson),
        courtship: _list(json['courtship'], StrategyCellExport.fromJson),
        assignmentCriteria: _list(
            json['assignment_criteria'], AssignmentCriterionExport.fromJson),
      );
}

/// One prototype assignment criterion (prototype_assignment_criteria row):
/// the ontogeny compares [formula] against [threshold] with [operator] to pick
/// the prototype on hatching; [priority] orders the criteria.
class AssignmentCriterionExport {
  final int priority;
  final String formula;
  final String operator;
  final double threshold;

  AssignmentCriterionExport({
    required this.priority,
    this.formula = '0',
    this.operator = '>',
    this.threshold = 0,
  });

  Map<String, dynamic> toJson() => {
        'priority': priority,
        'formula': formula,
        'operator': operator,
        'threshold': threshold,
      };

  factory AssignmentCriterionExport.fromJson(Map<String, dynamic> json) =>
      AssignmentCriterionExport(
        priority: json['priority'] as int? ?? 0,
        formula: json['formula'] as String? ?? '0',
        operator: json['operator'] as String? ?? '>',
        threshold: (json['threshold'] as num?)?.toDouble() ?? 0,
      );
}

/// Exported reproduction configuration (the project singleton) plus the gamete
/// costs, which refer to nutrients by name.
class ReproductionSetExport {
  final int schemaVersion;
  final Map<String, String> formulas;
  final List<GameteCostExport> gameteCosts;
  ReproductionSetExport({
    this.schemaVersion = currentSchemaVersion,
    required this.formulas,
    required this.gameteCosts,
  });

  Map<String, dynamic> toJson() => {
        'schema_version': schemaVersion,
        'type': 'reproduction_set',
        'reproduction': formulas,
        'gamete_costs': gameteCosts.map((g) => g.toJson()).toList(),
      };

  factory ReproductionSetExport.fromJson(Map<String, dynamic> json) =>
      ReproductionSetExport(
        schemaVersion: json['schema_version'] as int? ?? 1,
        formulas: {
          for (final e in ((json['reproduction'] ?? {}) as Map).entries)
            e.key as String: e.value as String,
        },
        gameteCosts: _list(json['gamete_costs'], GameteCostExport.fromJson),
      );
}

/// Project-wide settings (the project_info singleton). A key that is absent
/// keeps the current value; `"seed": null` clears the seed (random runs).
class ProjectSettingsExport {
  final int schemaVersion;
  final int? seed;
  final int maxPerceptionRadius;

  ProjectSettingsExport({
    this.schemaVersion = currentSchemaVersion,
    this.seed,
    this.maxPerceptionRadius = 0,
  });

  Map<String, dynamic> toJson() => {
        'schema_version': schemaVersion,
        'type': 'project_settings',
        'seed': seed,
        'max_perception_radius': maxPerceptionRadius,
      };
}

class GameteCostExport {
  final String sex; // 'M' or 'F'
  final String nutrient; // nutrient name
  final String costFormula;
  GameteCostExport({
    required this.sex,
    required this.nutrient,
    required this.costFormula,
  });

  Map<String, dynamic> toJson() =>
      {'sex': sex, 'nutrient': nutrient, 'cost_formula': costFormula};

  factory GameteCostExport.fromJson(Map<String, dynamic> json) =>
      GameteCostExport(
        sex: json['sex'] as String,
        nutrient: json['nutrient'] as String,
        costFormula: json['cost_formula'] as String? ?? '5',
      );
}

/// One row of an interaction or attractiveness matrix. References go by name;
/// a null stage or prototype means "any". Which fields apply depends on the
/// matrix: [substrate] (substrate matrices), [nutrient] (source matrices),
/// [observedStage]/[observedPrototype] (agent matrices), [behaviorIndex] and
/// [formula] (interaction) or [attractivenessFormula] and [radiusFormula]
/// (attractiveness).
class MatrixRowExport {
  final String? substrate;
  final String? nutrient;
  final String? observedStage;
  final String? observedPrototype;
  final String? perceiverStage;
  final String? perceiverPrototype;
  final int? behaviorIndex;
  final String? formula;
  final String? attractivenessFormula;
  final String? radiusFormula;
  MatrixRowExport({
    this.substrate,
    this.nutrient,
    this.observedStage,
    this.observedPrototype,
    this.perceiverStage,
    this.perceiverPrototype,
    this.behaviorIndex,
    this.formula,
    this.attractivenessFormula,
    this.radiusFormula,
  });

  /// The has* flags tell which observed-element keys the matrix has, so that an
  /// "any" observed stage is written as an explicit null.
  Map<String, dynamic> toJson({
    bool hasSubstrate = false,
    bool hasNutrient = false,
    bool hasObservedAgent = false,
    bool isInteraction = false,
  }) =>
      {
        if (hasSubstrate) 'substrate': substrate,
        if (hasNutrient) 'nutrient': nutrient,
        if (hasObservedAgent) 'observed_stage': observedStage,
        if (hasObservedAgent) 'observed_prototype': observedPrototype,
        'perceiver_stage': perceiverStage,
        'perceiver_prototype': perceiverPrototype,
        if (isInteraction) 'behavior_index': behaviorIndex,
        if (isInteraction) 'formula': formula,
        if (!isInteraction) 'attractiveness_formula': attractivenessFormula,
        if (!isInteraction) 'radius_formula': radiusFormula,
      };

  factory MatrixRowExport.fromJson(Map<String, dynamic> json) =>
      MatrixRowExport(
        substrate: json['substrate'] as String?,
        nutrient: json['nutrient'] as String?,
        observedStage: json['observed_stage'] as String?,
        observedPrototype: json['observed_prototype'] as String?,
        perceiverStage: json['perceiver_stage'] as String?,
        perceiverPrototype: json['perceiver_prototype'] as String?,
        behaviorIndex: json['behavior_index'] as int?,
        formula: json['formula'] as String?,
        attractivenessFormula: json['attractiveness_formula'] as String?,
        radiusFormula: json['radius_formula'] as String?,
      );
}

/// Exported interaction and attractiveness matrices of substrates, nutrient
/// sources, agents and oviposition sites. Same layout as the Go importer
/// (`jsonexchange.InteractionSetExport`).
class InteractionSetExport {
  final int schemaVersion;
  final List<MatrixRowExport> substrateInteraction;
  final List<MatrixRowExport> substrateAttractiveness;
  final List<MatrixRowExport> sourceInteraction;
  final List<MatrixRowExport> sourceAttractiveness;
  final List<MatrixRowExport> agentInteraction;
  final List<MatrixRowExport> agentAttractiveness;
  final List<MatrixRowExport> ovipositionInteraction;
  final List<MatrixRowExport> ovipositionAttractiveness;
  InteractionSetExport({
    this.schemaVersion = currentSchemaVersion,
    this.substrateInteraction = const [],
    this.substrateAttractiveness = const [],
    this.sourceInteraction = const [],
    this.sourceAttractiveness = const [],
    this.agentInteraction = const [],
    this.agentAttractiveness = const [],
    this.ovipositionInteraction = const [],
    this.ovipositionAttractiveness = const [],
  });

  Map<String, dynamic> toJson() {
    List<Map<String, dynamic>> rows(
      List<MatrixRowExport> l, {
      bool substrate = false,
      bool nutrient = false,
      bool agent = false,
      bool interaction = false,
    }) =>
        l
            .map((r) => r.toJson(
                  hasSubstrate: substrate,
                  hasNutrient: nutrient,
                  hasObservedAgent: agent,
                  isInteraction: interaction,
                ))
            .toList();
    return {
      'schema_version': schemaVersion,
      'type': 'interaction_set',
      'substrate_interaction':
          rows(substrateInteraction, substrate: true, interaction: true),
      'substrate_attractiveness':
          rows(substrateAttractiveness, substrate: true),
      'source_interaction':
          rows(sourceInteraction, nutrient: true, interaction: true),
      'source_attractiveness': rows(sourceAttractiveness, nutrient: true),
      'agent_interaction':
          rows(agentInteraction, agent: true, interaction: true),
      'agent_attractiveness': rows(agentAttractiveness, agent: true),
      'oviposition_interaction':
          rows(ovipositionInteraction, interaction: true),
      'oviposition_attractiveness': rows(ovipositionAttractiveness),
    };
  }

  factory InteractionSetExport.fromJson(Map<String, dynamic> json) {
    List<MatrixRowExport> l(String key) => _list(json[key], MatrixRowExport.fromJson);
    return InteractionSetExport(
      schemaVersion: json['schema_version'] as int? ?? 1,
      substrateInteraction: l('substrate_interaction'),
      substrateAttractiveness: l('substrate_attractiveness'),
      sourceInteraction: l('source_interaction'),
      sourceAttractiveness: l('source_attractiveness'),
      agentInteraction: l('agent_interaction'),
      agentAttractiveness: l('agent_attractiveness'),
      ovipositionInteraction: l('oviposition_interaction'),
      ovipositionAttractiveness: l('oviposition_attractiveness'),
    );
  }
}
