<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import type { AWSServiceNode, AWSServiceEdge } from './types';

  export let activeService: string | null = null;
  export let animateFlow: boolean = false;

  let canvas: HTMLCanvasElement;
  let ctx: CanvasRenderingContext2D | null;
  let animationIndex = 0;
  let animationInterval: number | null = null;

  const services: AWSServiceNode[] = [
    { id: 'user', label: 'User\nQuery', type: 'input', x: 100, y: 300, color: '#FF6B6B' },
    { id: 'apigw', label: 'API\nGateway', type: 'service', x: 250, y: 300, color: '#4ECDC4' },
    { id: 'lambda', label: 'Lambda', type: 'compute', x: 400, y: 300, color: '#95E1D3' },
    { id: 'bedrock', label: 'Bedrock\nEmbeddings', type: 'ai', x: 400, y: 150, color: '#A8D8EA' },
    { id: 'opensearch', label: 'OpenSearch', type: 'search', x: 550, y: 200, color: '#F38181' },
    { id: 'neptune', label: 'Neptune\nGraph', type: 'graph', x: 550, y: 400, color: '#AA96DA' },
    { id: 's3', label: 'S3\nDocuments', type: 'storage', x: 700, y: 300, color: '#FCBAD3' },
    { id: 'results', label: 'Results', type: 'output', x: 850, y: 300, color: '#FFD93D' }
  ];

  const connections: AWSServiceEdge[] = [
    { from: 'user', to: 'apigw', label: 'HTTP' },
    { from: 'apigw', to: 'lambda', label: 'Invoke' },
    { from: 'lambda', to: 'bedrock', label: 'Embed' },
    { from: 'lambda', to: 'opensearch', label: 'Vector' },
    { from: 'lambda', to: 'neptune', label: 'Graph' },
    { from: 'opensearch', to: 's3', label: 'Fetch' },
    { from: 'neptune', to: 's3', label: 'Fetch' },
    { from: 's3', to: 'results', label: 'Return' },
  ];

  onMount(() => {
    if (canvas) {
      ctx = canvas.getContext('2d');
      draw();
    }
  });

  function draw() {
    if (!ctx || !canvas) return;

    ctx.clearRect(0, 0, canvas.width, canvas.height);

    // Draw connections
    connections.forEach(conn => {
      const fromService = services.find(s => s.id === conn.from);
      const toService = services.find(s => s.id === conn.to);

      if (fromService && toService) {
        const isActive = activeService === conn.from || activeService === conn.to;

        ctx.beginPath();
        ctx.moveTo(fromService.x, fromService.y);
        ctx.lineTo(toService.x, toService.y);
        ctx.strokeStyle = isActive ? '#333' : '#ddd';
        ctx.lineWidth = isActive ? 3 : 2;
        ctx.stroke();

        // Draw arrow
        const angle = Math.atan2(toService.y - fromService.y, toService.x - fromService.x);
        const arrowLength = 10;
        ctx.beginPath();
        ctx.moveTo(toService.x - 35 * Math.cos(angle), toService.y - 35 * Math.sin(angle));
        ctx.lineTo(
          toService.x - 35 * Math.cos(angle) - arrowLength * Math.cos(angle - Math.PI / 6),
          toService.y - 35 * Math.sin(angle) - arrowLength * Math.sin(angle - Math.PI / 6)
        );
        ctx.lineTo(
          toService.x - 35 * Math.cos(angle) - arrowLength * Math.cos(angle + Math.PI / 6),
          toService.y - 35 * Math.sin(angle) - arrowLength * Math.sin(angle + Math.PI / 6)
        );
        ctx.closePath();
        ctx.fillStyle = isActive ? '#333' : '#ddd';
        ctx.fill();

        // Draw label
        if (isActive) {
          const midX = (fromService.x + toService.x) / 2;
          const midY = (fromService.y + toService.y) / 2;
          ctx.fillStyle = '#666';
          ctx.font = '10px Arial';
          ctx.textAlign = 'center';
          ctx.fillText(conn.label, midX, midY - 5);
        }
      }
    });

    // Draw service nodes
    services.forEach(service => {
      const isActive = activeService === service.id;

      ctx.beginPath();
      ctx.arc(service.x, service.y, 30, 0, Math.PI * 2);
      ctx.fillStyle = isActive ? service.color : service.color + 'AA';
      ctx.fill();
      ctx.strokeStyle = isActive ? '#333' : '#999';
      ctx.lineWidth = isActive ? 3 : 2;
      ctx.stroke();

      // Draw label
      ctx.fillStyle = '#333';
      ctx.font = isActive ? 'bold 12px Arial' : '11px Arial';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';

      const lines = service.label.split('\n');
      lines.forEach((line, i) => {
        ctx!.fillText(line, service.x, service.y + (i - lines.length / 2 + 0.5) * 14);
      });
    });
  }

  function handleClick(event: MouseEvent) {
    const rect = canvas.getBoundingClientRect();
    const x = event.clientX - rect.left;
    const y = event.clientY - rect.top;

    const clickedService = services.find(service => {
      const dx = x - service.x;
      const dy = y - service.y;
      return Math.sqrt(dx * dx + dy * dy) <= 30;
    });

    if (clickedService) {
      activeService = activeService === clickedService.id ? null : clickedService.id;
    }
  }

  $: if (ctx) {
    draw();
  }

  $: {
    // Clear any existing animation
    if (animationInterval !== null) {
      clearInterval(animationInterval);
      animationInterval = null;
    }

    // Start new animation if animateFlow is true
    if (animateFlow && ctx) {
      const flowPath = ['user', 'apigw', 'lambda', 'bedrock', 'opensearch', 'neptune', 's3', 'results'];
      animationIndex = 0;
      
      animationInterval = setInterval(() => {
        if (animationIndex < flowPath.length) {
          activeService = flowPath[animationIndex];
          animationIndex++;
        } else {
          if (animationInterval !== null) {
            clearInterval(animationInterval);
            animationInterval = null;
          }
          animationIndex = 0;
          activeService = null;
        }
      }, 500);
    }
  }

  onDestroy(() => {
    if (animationInterval !== null) {
      clearInterval(animationInterval);
    }
  });
</script>

<div class="architecture-container">
  <h3>AWS Architecture Flow</h3>
  <canvas
    bind:this={canvas}
    width="1000"
    height="600"
    on:click={handleClick}
  ></canvas>
  <p class="hint">Click on nodes to highlight connections</p>
</div>

<style>
  .architecture-container {
    background: white;
    padding: 20px;
    border-radius: 8px;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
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

  .hint {
    margin-top: 10px;
    color: #666;
    font-size: 14px;
  }
</style>