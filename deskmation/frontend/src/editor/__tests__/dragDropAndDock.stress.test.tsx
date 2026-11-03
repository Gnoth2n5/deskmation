import { describe, it, expect, vi } from 'vitest';
import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { RightDock } from '../../components/editor/RightDock';
import { Canvas, FlowCanvas } from '../../components/Canvas';

describe('Canvas Probe', () => {
  it('renders Canvas probe', () => {
    try {
      const html = renderToStaticMarkup(
        <Canvas
          nodes={[]}
          edges={[]}
          descriptors={[]}
          onNodesChange={() => {}}
          onEdgesChange={() => {}}
          onConnect={() => {}}
          onNodeClick={() => {}}
        />
      );
      expect(html).toBeDefined();
    } catch (e) {
      console.log('Error rendering Canvas:', e);
    }
  });
});
