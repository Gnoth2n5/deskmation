import { mapConnectionsByDestination } from '../../../../packages/workflow/src/common/map-connections-by-destination';
import { getParentNodes } from '../../../../packages/workflow/src/common/get-parent-nodes';
import type { IConnections } from '../../../../packages/workflow/src/interfaces';
import type { Connections, Workflow } from '../types/workflow';

function isMainConnections(connections: Connections): connections is Connections & IConnections {
 return Object.values(connections).every((types) => Object.entries(types).every(([type, ports]) => type === 'main' && ports.every((targets) => targets.every((target) => target.type === 'main'))));
}

export function getNodeInputSignature(workflow: Workflow, nodeId: string): string {
 try {
  if (!isMainConnections(workflow.connections)) return JSON.stringify(workflow);
  const parents = new Set(getParentNodes(mapConnectionsByDestination(workflow.connections), nodeId));
  return JSON.stringify({
   nodes: workflow.nodes.filter((node) => parents.has(node.id)).map(({ position: _position, ...node }) => node),
   connections: workflow.connections,
   settings: workflow.settings,
   pins: Object.entries(workflow.pinData ?? {}).filter(([id]) => parents.has(id)),
  });
 } catch { return JSON.stringify(workflow); }
}
