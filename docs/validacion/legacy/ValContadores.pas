unit ValContadores;
{ VALIDACION (docs/validacion/README.md): contadores de eventos acumulados.
  Los incrementan las copias de Agentes.pas y Proyectos.pas de esta carpeta y
  los lee el arnés al final de cada ciclo. Mismo orden que las columnas de
  engine_go/cmd/validate (world.EventStats). }
{$mode objfpc}{$H+}
interface
const
  vcDecMover = 0;
  vcDecReposar = 1;
  vcDecComer = 2;
  vcDecDesplegarPelea = 3;
  vcDecEscalarPelea = 4;
  vcDecRetirarse = 5;
  vcDecDesplegarCortejo = 6;
  vcDecEscalarCortejo = 7;
  vcDecAceptar = 8;
  vcDecRechazar = 9;
  vcDecOvipositar = 10;
  vcDecMorir = 11;
  vcPeleasIniciadas = 12;
  vcCortejosIniciados = 13;
  vcVictorias = 14;
  vcCopulas = 15;
  vcPaquetes = 16;
  vcFertilizados = 17;
  vcPuestos = 18;
  vcEclosiones = 19;
  vcMuertesInanicion = 20;
  vcMuertesVejez = 21;
  vcMuertesDecision = 22;
  vcMuertesHuevo = 23;
  vcNumContadores = 24;
var
  ValC: array[0..vcNumContadores - 1] of Int64;
implementation
end.
