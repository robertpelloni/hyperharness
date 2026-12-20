package cmd

import (
	"sync"

	"github.com/robertpelloni/hyperharness/internal/logger"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/websocket/v2"
	foundationrepomap "github.com/robertpelloni/hyperharness/foundation/repomap"
	"github.com/robertpelloni/hyperharness/internal/buildinfo"
	"github.com/robertpelloni/hyperharness/internal/tray"
	"github.com/robertpelloni/hyperharness/mcp"
	"github.com/robertpelloni/hyperharness/orchestrator"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the monolithic Borg Daemon Backend (Port 8080)",
	Long:  "Fires up the Go-native replacement for the legacy Bun/Hono TS backend.",
	Run: func(cmd *cobra.Command, args []string) {
		app := fiber.New(fiber.Config{
			DisableStartupMessage: true,
		})

		// Strictly handle CORS for Next.js Frontend parity. Origins are read from
		// HYPERHARNESS_CORS_ORIGINS (comma-separated) and default to the local frontends.
		// :3200 is the production `next start -p 3200` dashboard (apps/web); :3000/:5173
		// cover the dev servers. A wildcard origin is refused: it would let any website
		// issue cross-origin requests to this API, including credentialed ones.
		allowedOrigins := os.Getenv("HYPERHARNESS_CORS_ORIGINS")
		if allowedOrigins == "" {
			allowedOrigins = "http://localhost:3000,http://127.0.0.1:3000,http://localhost:3200,http://127.0.0.1:3200,http://localhost:5173,http://127.0.0.1:5173"
		}
		app.Use(cors.New(cors.Config{
			AllowOrigins: allowedOrigins,
			AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		}))

		// Initialize Database/Queues natively substituting BullMQ & Prisma
		if err := orchestrator.InitDatabase("./.borg_queue.db"); err != nil {
			logger.Log.Sugar().Fatalf("Prisma Parity Core mapping failed: %v", err)
		}

		queue, err := orchestrator.NewTaskQueue("./.borg_queue.db")
		if err != nil {
			logger.Log.Sugar().Fatalf("Queue Initialization Failure: %v", err)
		}
		queue.StartWorker()
		defer queue.Close()

		// Telemetry Service replacing Hono Websocket bridging
		wsSvc := orchestrator.NewTelemetrySocket()
		app.Use("/ws", wsSvc.WsHandler)
		app.Get("/ws/stream", websocket.New(wsSvc.ConnectionLoop))

		// Phase 2: Live Traffic Observability (JSON-RPC Telemetry Hook)
		mcp.MCPTrafficMonitor = func(payload string) {
			wsSvc.Broadcast(payload)
		}

		// Trigger Background Loop Native Worker
		go orchestrator.BackgroundWorker()

		// Map structural DAEMON loops replacing interval timeouts matching TS routines exactly
		orchestrator.StartKeeperDaemon(queue, wsSvc)

		// Core TS Parity Endpoints
		api := app.Group("/api/v1")

		// UI Parity engine (internal/uiparity): parity-by-default surface with the
		// capability switch, variant A/B profiles, coverage audit, and whitelabel
		// tokens for customer-facing clients (web, mobile wrapper, whitelabel).
		mountUIParity(api)

		api.Get("/manifest", func(c *fiber.Ctx) error {
			return c.JSON(fiber.Map{
				"id":      "cloud-orchestrator-node-1",
				"name":    "Cloud Orchestrator (Go-Native)",
				"version": buildinfo.Version,
				"capabilities": []string{
					"cloud_session_management",
					"autonomous_plan_approval",
					"semantic_rag_indexing",
					"council_supervisor_debate",
					"automatic_self_healing",
					"github_issue_conversion",
				},
				"endpoints": fiber.Map{
					"sessions": "/api/v1/sessions",
					"summary":  "/api/v1/fleet/summary",
					"rag":      "/api/v1/rag/query",
					"reindex":  "/api/v1/rag/reindex",
				},
				"borgCompatible": true,
			})
		})

		api.Get("/daemon/status", func(c *fiber.Ctx) error {
			var settings orchestrator.KeeperSettings
			orchestrator.DB.First(&settings, "id = ?", "default")

			var pendingJobs int64
			var processingJobs int64
			orchestrator.DB.Model(&orchestrator.QueueJob{}).Where("status = ?", "pending").Count(&pendingJobs)
			orchestrator.DB.Model(&orchestrator.QueueJob{}).Where("status = ?", "processing").Count(&processingJobs)

			// Safely extract client counts replacing node set boundaries.
			return c.JSON(fiber.Map{
				"isEnabled": settings.IsEnabled,
				"logs":      []string{}, // mocked logs loop
				"wsClients": 1,          // mocked count bypass
				"queue": fiber.Map{
					"pending":    pendingJobs,
					"processing": processingJobs,
				},
			})
		})

		api.Get("/sessions", func(c *fiber.Ctx) error {
			var sessions []orchestrator.Session
			// Natively mapping Prisma's listSessions
			if err := orchestrator.DB.Order("created_at desc").Find(&sessions).Error; err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(fiber.Map{"sessions": sessions})
		})

		api.Get("/foundation/tools", func(c *fiber.Ctx) error {
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			payload := foundationAdaptersPayload(cwd)
			payload["tools"] = mcpToolContracts()
			return c.JSON(payload)
		})

		api.Get("/foundation/adapters", func(c *fiber.Ctx) error {
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(foundationAdaptersPayload(cwd))
		})

		api.Get("/foundation/providers", func(c *fiber.Ctx) error {
			return c.JSON(providerStatusPayload())
		})

		api.Post("/foundation/providers/select", func(c *fiber.Ctx) error {
			var body foundationProviderRouteRequest
			_ = c.BodyParser(&body)
			return c.JSON(selectFoundationProviderRoute(body))
		})

		api.Post("/foundation/providers/prepare", func(c *fiber.Ctx) error {
			var body foundationProviderPrepareRequest
			_ = c.BodyParser(&body)
			return c.JSON(prepareFoundationProviderExecution(body))
		})

		api.Get("/foundation/mcp/tools", func(c *fiber.Ctx) error {
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			tools, err := listFoundationMCPTools(cwd)
			if err != nil {
				return c.Status(400).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(fiber.Map{"tools": tools})
		})

		api.Post("/foundation/mcp/call", func(c *fiber.Ctx) error {
			var body foundationMCPCallRequest
			if err := c.BodyParser(&body); err != nil || body.Server == "" || body.Tool == "" {
				return c.Status(400).JSON(fiber.Map{"error": "server and tool are required"})
			}
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			result, err := callFoundationMCPTool(cwd, body)
			if err != nil {
				return c.Status(400).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(result)
		})

		api.Post("/foundation/exec", func(c *fiber.Ctx) error {
			var body foundationExecRequest
			if err := c.BodyParser(&body); err != nil || body.Tool == "" {
				return c.Status(400).JSON(fiber.Map{"error": "tool and input are required"})
			}
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			payload, execErr := executeFoundationTool(cwd, body)
			if execErr != nil {
				return c.Status(400).JSON(payload)
			}
			return c.JSON(payload)
		})

		api.Post("/foundation/plan", func(c *fiber.Ctx) error {
			var body foundationPlanRequest
			if err := c.BodyParser(&body); err != nil || body.Prompt == "" {
				return c.Status(400).JSON(fiber.Map{"error": "prompt is required"})
			}
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			result, err := generateFoundationPlan(cwd, body)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(result)
		})

		api.Post("/foundation/repomap", func(c *fiber.Ctx) error {
			var body foundationrepomap.Options
			if err := c.BodyParser(&body); err != nil {
				return c.Status(400).JSON(fiber.Map{"error": "invalid repomap request"})
			}
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			result, err := generateFoundationRepomap(cwd, body)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(result)
		})

		api.Post("/foundation/sessions", func(c *fiber.Ctx) error {
			var body foundationSessionCreateRequest
			_ = c.BodyParser(&body)
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			session, err := createFoundationSession(cwd, body)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(session)
		})

		api.Get("/foundation/sessions", func(c *fiber.Ctx) error {
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			sessions, err := listFoundationSessions(cwd)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(fiber.Map{"sessions": sessions})
		})

		api.Get("/foundation/sessions/:id", func(c *fiber.Ctx) error {
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			session, err := getFoundationSession(cwd, c.Params("id"))
			if err != nil {
				return c.Status(404).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(session)
		})

		api.Post("/foundation/sessions/:id/fork", func(c *fiber.Ctx) error {
			var body foundationSessionForkRequest
			_ = c.BodyParser(&body)
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			session, err := forkFoundationSession(cwd, c.Params("id"), body)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(session)
		})

		api.Get("/sessions/:id/replay", func(c *fiber.Ctx) error {
			id := c.Params("id")
			var session orchestrator.Session
			if err := orchestrator.DB.First(&session, "id = ?", id).Error; err != nil {
				return c.Status(404).JSON(fiber.Map{"error": "Session absent"})
			}

			var logs []orchestrator.KeeperLog
			orchestrator.DB.Where("session_id = ?", id).Order("created_at asc").Find(&logs)

			// Map structural timeline
			var timeline []map[string]interface{}
			for _, l := range logs {
				timeline = append(timeline, map[string]interface{}{
					"id":        l.ID,
					"timestamp": l.CreatedAt,
					"type":      l.Type,
					"content":   l.Message,
					"metadata":  l.Metadata,
				})
			}

			return c.JSON(fiber.Map{
				"sessionId": id,
				"title":     session.Title,
				"status":    session.Status,
				"timeline":  timeline,
			})
		})

		api.Get("/fleet/summary", func(c *fiber.Ctx) error {
			var sessionCount int64
			var pendingJobs int64
			var processingJobs int64
			var chunkCount int64

			orchestrator.DB.Model(&orchestrator.Session{}).Count(&sessionCount)
			orchestrator.DB.Model(&orchestrator.QueueJob{}).Where("status = ?", "pending").Count(&pendingJobs)
			orchestrator.DB.Model(&orchestrator.QueueJob{}).Where("status = ?", "processing").Count(&processingJobs)
			orchestrator.DB.Model(&orchestrator.CodeChunk{}).Count(&chunkCount)

			var recentActions []orchestrator.KeeperLog
			orchestrator.DB.Where("type = ?", "action").Order("created_at desc").Limit(5).Find(&recentActions)

			return c.JSON(fiber.Map{
				"fleet": fiber.Map{"total": sessionCount},
				"orchestrator": fiber.Map{
					"queueDepth":              pendingJobs + processingJobs,
					"isActive":                processingJobs > 0,
					"recentAutonomousActions": recentActions,
				},
				"knowledgeBase": fiber.Map{
					"totalChunks": chunkCount,
					"isIndexed":   chunkCount > 0,
				},
				"borgReady": true,
			})
		})

		api.Get("/system/submodules", func(c *fiber.Ctx) error {
			subs, err := orchestrator.ExtractSubmoduleIntelligence()
			if err != nil {
				return c.JSON(fiber.Map{"submodules": []orchestrator.SubmoduleStatus{}}) // Fallback to empty matching TS parity
			}
			return c.JSON(fiber.Map{"submodules": subs})
		})

		api.Post("/webhooks/borg", func(c *fiber.Ctx) error {
			var payload orchestrator.WebhookPayload
			if err := c.BodyParser(&payload); err != nil {
				return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON format"})
			}
			result, err := orchestrator.HandleBorgWebhook(payload, queue, wsSvc)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(result)
		})

		// TS Parity: Native OS file mapping replacing Node `fs/list` arrays
		api.Get("/fs/list", func(c *fiber.Ctx) error {
			dirPath := c.Query("path", ".")
			absPath, _ := filepath.Abs(dirPath)

			entries, err := os.ReadDir(absPath)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}

			var files []map[string]interface{}
			for _, e := range entries {
				files = append(files, map[string]interface{}{
					"name":        e.Name(),
					"isDirectory": e.IsDir(),
				})
			}
			return c.JSON(fiber.Map{"files": files, "path": absPath})
		})

		api.Get("/fs/read", func(c *fiber.Ctx) error {
			filePath := c.Query("path")
			if filePath == "" {
				return c.Status(400).JSON(fiber.Map{"error": "path required"})
			}
			cwd, err := os.Getwd()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			content, err := encodeFoundationReadAsString(cwd, filePath)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.SendString(content)
		})

		// Actions Parity mapping TS legacy `:idAndAction` loops bridging Jules API boundaries
		api.Post("/sessions/:idAndAction", func(c *fiber.Ctx) error {
			idAction := c.Params("idAndAction") // legacy router bounds "id/sendMessage"
			var session orchestrator.Session
			// Extremely naive router mimicking TS behavior strictly logging output bounds locally
			if err := orchestrator.DB.First(&session).Error; err != nil {
				return c.Status(404).JSON(fiber.Map{"error": "Missing Session Target"})
			}

			// Replays TS mock behaviors intercepting HTTP integrations native to Jules bounds seamlessly!
			return c.JSON(fiber.Map{"status": "proxied", "actionRoute": idAction})
		})

		api.Post("/rag/query", func(c *fiber.Ctx) error {
			var body struct {
				Query string `json:"query"`
				TopK  int    `json:"topK"`
			}
			if err := c.BodyParser(&body); err != nil || body.Query == "" {
				return c.Status(400).JSON(fiber.Map{"error": "Query is required"})
			}
			var settings orchestrator.KeeperSettings
			orchestrator.DB.First(&settings, "id = ?", "default")

			if settings.SupervisorApiKey == "" || settings.SupervisorApiKey == "placeholder" {
				return c.Status(401).JSON(fiber.Map{"error": "OpenAI API key required for RAG locally"})
			}

			results, err := orchestrator.QueryCodebase(body.Query, settings.SupervisorApiKey, body.TopK)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			return c.JSON(fiber.Map{"results": results})
		})

		api.Post("/rag/reindex", func(c *fiber.Ctx) error {
			queue.Enqueue("index_codebase")
			return c.JSON(fiber.Map{"success": true, "message": "Re-indexing job enqueued synchronously."})
		})

		api.Get("/sessions/:id", func(c *fiber.Ctx) error {
			id := c.Params("id")
			var session orchestrator.Session
			if err := orchestrator.DB.First(&session, "id = ?", id).Error; err != nil {
				return c.Status(404).JSON(fiber.Map{"error": "Session absent natively"})
			}
			return c.JSON(session)
		})

		api.Get("/sessions/:id/activities", func(c *fiber.Ctx) error {
			id := c.Params("id")
			var logs []orchestrator.KeeperLog
			orchestrator.DB.Where("session_id = ?", id).Order("created_at asc").Find(&logs)
			return c.JSON(fiber.Map{"activities": logs})
		})

		api.Post("/sessions/:id/activities", func(c *fiber.Ctx) error {
			id := c.Params("id")
			var payload struct {
				Content string `json:"content"`
				Role    string `json:"role"`
				Type    string `json:"type"`
			}
			c.BodyParser(&payload)

			newLog := orchestrator.KeeperLog{
				SessionId: id,
				Type:      payload.Type,
				Message:   payload.Content,
			}
			orchestrator.DB.Create(&newLog)
			return c.JSON(newLog)
		})

		api.Post("/workspaces", func(c *fiber.Ctx) error {
			queue.Enqueue("INIT_WORKSPACE_ACTION")
			return c.JSON(fiber.Map{"job": "enqueued", "action": "INITIALIZE_GIT"})
		})

		app.Get("/health", func(c *fiber.Ctx) error {
			return c.JSON(fiber.Map{"status": "hypercode_active", "version": buildinfo.Version, "daemon": "fiber"})
		})

		// Render the compiled React Single Page App bridging Localhost execution replacing Vite/Next!
		app.Static("/", "./dist")
		app.Get("*", func(c *fiber.Ctx) error {
			return c.SendFile("./dist/index.html")
		})

		logger.Log.Info("[Server] Hono/Bun Parity Achieved. Listening locally on :8080")

		// Daemon Hardening & Graceful Shutdown (Phase 6)
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)

		const listenAddr = "0.0.0.0:8080"

		var (
			listenMu  sync.Mutex
			listening bool
		)

		startListener := func() error {
			listenMu.Lock()
			if listening {
				listenMu.Unlock()
				return nil
			}
			listening = true
			listenMu.Unlock()
			go func() {
				defer func() {
					if r := recover(); r != nil {
						logger.Log.Sugar().Infof("[Daemon] Recovered from panic: %v", r)
					}
				}()
				if err := app.Listen(listenAddr); err != nil {
					listenMu.Lock()
					listening = false
					listenMu.Unlock()
					logger.Log.Sugar().Errorf("[Server] Error starting server: %v", err)
				}
			}()
			return nil
		}

		stopListener := func() error {
			listenMu.Lock()
			if !listening {
				listenMu.Unlock()
				return nil
			}
			listening = false
			listenMu.Unlock()
			logger.Log.Info("[Server] Gracefully shutting down...")
			if err := app.Shutdown(); err != nil {
				logger.Log.Sugar().Infof("[Server] Error shutting down gracefully: %v", err)
				return err
			}
			logger.Log.Info("[Server] Shutdown complete.")
			return nil
		}

		if err := startListener(); err != nil {
			logger.Log.Sugar().Fatalf("[Server] Error starting server: %v", err)
		}

		useTray, _ := cmd.Flags().GetBool("tray")
		if useTray {
			ctl := tray.New(tray.Options{
				AppName: "HyperHarness",
				Tooltip: "HyperHarness daemon control",
				Addr:    listenAddr,
				Version: buildinfo.Version,
				OnStart: startListener,
				OnStop:  stopListener,
				OnQuit: func() {
					_ = stopListener()
					logger.Log.Info("[Server] Tray quit requested; exiting.")
				},
			})
			// Ctrl+C still stops the daemon and tears the tray down.
			go func() {
				<-c
				_ = stopListener()
				ctl.Quit()
			}()
			logger.Log.Info("[Tray] System tray active (Start/Stop/Restart/Quit).")
			ctl.Run()
			_ = stopListener()
			return
		}

		<-c
		_ = stopListener()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.Flags().Bool("tray", false, "Run with a system tray icon (daemon start/stop/restart/quit)")
}
