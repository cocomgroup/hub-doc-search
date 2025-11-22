<script lang="ts">
  import { onMount } from 'svelte';
  import type { GraphNode, GraphEdge } from './types';

  export let nodes: GraphNode[] = [];
  export let edges: GraphEdge[] = [];
  export let title: string = "Document Relationship Graph";

  let canvas: HTMLCanvasElement;
  let ctx: CanvasRenderingContext2D | null;
  let hoveredNode: GraphNode | null = null;

  onMount(() => {
    if (canvas) {
      ctx = canvas.getContext('2d');
      calculateNodePositions();
      draw();
    }
  });

  function calculateNodePositions() {
    const centerX = 400;
    const centerY = 300;
    const radius = 200;

    nodes.forEach((node, index) => {
      const angle = (2 * Math.PI * index) / nodes.length;
      node.x = centerX + radius * Math.cos(angle);
      node.y = centerY + radius * Math.sin(angle);
    });
  }

  function draw() {
    if (!ctx || !canvas) return;

    ctx.clearRect(0, 0, canvas.width, canvas.height);

    // Draw edges
    edges.forEach(edge => {
      const fromNode = nodes.find(n => n.id === edge.from);
      const toNode = nodes.find(n => n.id === edge.to);

      if (fromNode && toNode && fromNode.x && fromNode.y && toNode.x && toNode.y) {
        ctx!.beginPath();
        ctx!.moveTo(fromNode.x, fromNode.y);
        ctx!.lineTo(toNode.x, toNode.y);
        ctx!.strokeStyle = '#ddd';
        ctx!.lineWidth = edge.weight * 3;
        ctx!.stroke();

        // Draw arrow
        const angle = Math.atan2(toNode.y - fromNode.y, toNode.x - fromNode.x);
        const arrowLength = 10;
        ctx!.beginPath();
        ctx!.moveTo(toNode.x, toNode.y);
        ctx!.lineTo(
          toNode.x - arrowLength * Math.cos(angle - Math.PI / 6),
          toNode.y - arrowLength * Math.sin(angle - Math.PI / 6)
        );
        ctx!.lineTo(
          toNode.x - arrowLength * Math.cos(angle + Math.PI / 6),
          toNode.y - arrowLength * Math.sin(angle + Math.PI / 6)
        );
        ctx!.closePath();
        ctx!.fillStyle = '#ddd';
        ctx!.fill();
      }
    });

    // Draw nodes
    nodes.forEach(node => {
      if (node.x && node.y) {
        const isHovered = hoveredNode?.id === node.id;
        const nodeRadius = (node.size || 50) / 2;

        ctx!.beginPath();
        ctx!.arc(node.x, node.y, nodeRadius, 0, Math.PI * 2);
        ctx!.fillStyle = isHovered ? node.color : node.color + 'CC';
        ctx!.fill();
        ctx!.strokeStyle = isHovered ? '#333' : '#999';
        ctx!.lineWidth = isHovered ? 3 : 2;
        ctx!.stroke();

        // Draw label
        ctx!.fillStyle = '#333';
        ctx!.font = isHovered ? 'bold 12px Arial' : '11px Arial';
        ctx!.textAlign = 'center';
        ctx!.textBaseline = 'middle';

        const maxWidth = 100;
        const words = node.label.split(' ');
        let line = '';
        let lines: string[] = [];

        words.forEach(word => {
          const testLine = line + word + ' ';
          const metrics = ctx!.measureText(testLine);
          if (metrics.width > maxWidth && line.length > 0) {
            lines.push(line);
            line = word + ' ';
          } else {
            line = testLine;
          }
        });
        lines.push(line);

        lines.forEach((line, i) => {
          ctx!.fillText(
            line.trim(),
            node.x!,
            node.y! + (i - lines.length / 2 + 0.5) * 14
          );
        });
      }
    });
  }

  function handleMouseMove(event: MouseEvent) {
    const rect = canvas.getBoundingClientRect();
    const x = event.clientX - rect.left;
    const y = event.clientY - rect.top;

    const clickedNode = nodes.find(node => {
      if (!node.x || !node.y) return false;
      const dx = x - node.x;
      const dy = y - node.y;
      const radius = (node.size || 50) / 2;
      return Math.sqrt(dx * dx + dy * dy) <= radius;
    });

    if (clickedNode !== hoveredNode) {
      hoveredNode = clickedNode || null;
      draw();
    }
  }

  $: if (nodes.length > 0 && ctx) {
    calculateNodePositions();
    draw();
  }
</script>

<div class="graph-container">
  <h3>{title}</h3>
  <canvas
    bind:this={canvas}
    width="800"
    height="600"
    on:mousemove={handleMouseMove}
  ></canvas>
  {#if hoveredNode}
    <div class="tooltip">
      <strong>{hoveredNode.label}</strong>
      <div>Category: {hoveredNode.type}</div>
      <div>Relevance: {(hoveredNode.size || 0).toFixed(1)}%</div>
    </div>
  {/if}
</div>

<style>
  .graph-container {
    background: white;
    padding: 20px;
    border-radius: 8px;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
    position: relative;
  }

  h3 {
    margin: 0 0 15px 0;
    color: #333;
    font-size: 18px;
  }

  canvas {
    border: 1px solid #ddd;
    border-radius: 4px;
    cursor: pointer;
    display: block;
  }

  .tooltip {
    position: absolute;
    top: 60px;
    right: 30px;
    background: rgba(0, 0, 0, 0.85);
    color: white;
    padding: 10px;
    border-radius: 4px;
    font-size: 14px;
    pointer-events: none;
  }

  .tooltip strong {
    display: block;
    margin-bottom: 5px;
  }

  .tooltip div {
    font-size: 12px;
    margin: 2px 0;
  }
</style>