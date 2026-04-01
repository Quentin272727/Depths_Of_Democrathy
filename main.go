package main

import (
	"fmt"
	"math"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// ─────────────────────────────────────────────────────────────────────────────
//  CONSTANTS
// ─────────────────────────────────────────────────────────────────────────────

const (
	SW = 1280
	SH = 720
	S  = 4 // pixel scale (each "pixel" = 4x4 real pixels)

	GRAVITY    = 0.42
	JUMP_FORCE = -9.8
	PSPEED     = 3.6
	MAX_FALL   = 13.0

	ATK_DUR   = 22
	ATK_CD    = 28
	PARRY_DUR = 24
	PARRY_WIN = 14
	DODGE_DUR = 20
	DODGE_SPD = 9.5
	DODGE_CD  = 52

	ESPD       = 1.2
	EAGGRO     = 290.0
	EATK_RANGE = 55.0
	EATK_CD    = 95
)

// ─────────────────────────────────────────────────────────────────────────────
//  PALETTE
// ─────────────────────────────────────────────────────────────────────────────

func rgb(r, g, b uint8) rl.Color     { return rl.Color{R: r, G: g, B: b, A: 255} }
func rgba(r, g, b, a uint8) rl.Color { return rl.Color{R: r, G: g, B: b, A: a} }

var (
	// Sky / atmosphere
	mcSkyDeep  = rgb(50, 140, 250)
	mcSkyMid   = rgb(51, 141, 210)
	mcSkyHoriz = rgb(51, 141, 210)
	mcFogFar   = rgba(80, 50, 120, 60)

	// Marble / stone
	mcMarbHL  = rgb(245, 238, 225)
	mcMarb    = rgb(218, 208, 192)
	mcMarbMid = rgb(188, 178, 162)
	mcMarbSh  = rgb(150, 140, 125)
	mcMarbDk  = rgb(110, 100, 88)
	mcStone   = rgb(95, 85, 72)
	mcStoneDk = rgb(65, 58, 48)

	// Gold
	mcGoldHL = rgb(255, 240, 140)
	mcGold   = rgb(245, 195, 65)
	mcGoldMd = rgb(200, 148, 35)
	mcGoldDk = rgb(140, 95, 20)
	pGoldDk  = mcGoldDk

	// Crimson (mc robe)
	mcCrimHL = rgb(255, 255, 255)
	mcCrim   = rgb(255, 255, 255)
	mcCrimMd = rgb(255, 255, 255)
	mcCrimDk = rgb(255, 255, 255)

	// Skin
	mcSkinHL = rgb(248, 210, 175)
	mcSkin   = rgb(228, 182, 138)
	mcSkinMd = rgb(195, 148, 105)
	mcSkinDk = rgb(155, 108, 72)

	// Hair white
	mcHairHL = rgb(255, 255, 255)
	mcHair   = rgb(240, 240, 245)
	mcHairDk = rgb(200, 200, 210)

	// Sword
	mcSwdHL = rgb(230, 245, 255)
	mcSwd   = rgb(195, 218, 255)
	mcSwdMd = rgb(148, 175, 218)
	mcSwdDk = rgb(88, 118, 165)

	// Enemy palette
	pBoneHL  = rgb(228, 220, 195)
	pBone    = rgb(200, 190, 165)
	pBoneMd  = rgb(162, 152, 128)
	pBoneDk  = rgb(115, 108, 88)
	pRust    = rgb(108, 78, 48)
	pRustDk  = rgb(72, 48, 28)
	mcRust   = rgb(108, 78, 48)
	mcRustDk = rgb(72, 48, 28)
	pEyeGlw  = rgb(165, 88, 225)
	pEyeGlw2 = rgb(220, 148, 255)

	// FX
	pBlood   = rgb(195, 22, 22)
	pBlood2  = rgb(245, 65, 48)
	pDivine  = rgba(255, 228, 115, 155)
	pStamUI  = rgb(72, 178, 252)
	mcStamUI = pStamUI
	pHPUI    = rgb(228, 52, 52)
)

// ─────────────────────────────────────────────────────────────────────────────
//  SPRITE PIXEL DRAWING
// ─────────────────────────────────────────────────────────────────────────────

// Draw one scaled pixel at sprite-local (px,py), flipped if needed
// spriteW = width of sprite in pixels (for flip)
func sp(bx, by, px2, py int32, flip bool, sprW int32, c rl.Color) {
	rx := px2
	if flip {
		rx = sprW - 1 - px2
	}
	rl.DrawRectangle(bx+rx*S, by+py*S, S, S, c)
}

// Shorthand builder
type SprCtx struct {
	bx, by int32
	flip   bool
	sprW   int32
}

func (s SprCtx) P(x, y int32, c rl.Color) {
	sp(s.bx, s.by, x, y, s.flip, s.sprW, c)
}
func (s SprCtx) PA(x, y int32, c rl.Color, a uint8) {
	sp(s.bx, s.by, x, y, s.flip, s.sprW, rgba(c.R, c.G, c.B, a))
}

// ─────────────────────────────────────────────────────────────────────────────
//  TYPES
// ─────────────────────────────────────────────────────────────────────────────

type State int

const (
	IDLE State = iota
	RUNNING
	JUMPING
	FALLING
	ATTACKING
	PARRYING
	DODGING
	HURT
	DEAD
)

type Particle struct {
	pos, vel      rl.Vector2
	life, maxLife float32
	col           rl.Color
	size          float32
	gravity       float32
}

type Platform struct {
	rect rl.Rectangle
	kind int
}

type Enemy struct {
	pos        rl.Vector2
	vel        rl.Vector2
	hp, maxHp  int
	state      State
	dir        float32
	atkCD      int
	hurtTimer  int
	deathTimer int
	animFrame  int
	animTick   int
}

type Player struct {
	pos        rl.Vector2
	vel        rl.Vector2
	hp, maxHp  int
	stamina    float32
	state      State
	dir        float32
	onGround   bool
	atkTimer   int
	atkCD      int
	parryTimer int
	dodgeTimer int
	dodgeCD    int
	dodgeDir   float32
	hurtTimer  int
	invTimer   int
	animFrame  int
	animTick   int
	rcCount    int
	rcTimer    int
	// hair wave
	hairWave float32
}

// ─────────────────────────────────────────────────────────────────────────────
//  GLOBALS
// ─────────────────────────────────────────────────────────────────────────────

var (
	player    Player
	enemies   []Enemy
	particles []Particle
	platforms []Platform
	camera    rl.Camera2D
	score     int
	shake     float32
	gameTime  int
	bgClouds  [8]struct{ x, y, spd float32 }
)

func v2(x, y float32) rl.Vector2 { return rl.Vector2{X: x, Y: y} }

func spawnFX(pos rl.Vector2, col rl.Color, n int, spd, grav float32) {
	for i := 0; i < n; i++ {
		a := rand.Float32() * math.Pi * 2
		s := spd * (0.4 + rand.Float32()*0.6)
		particles = append(particles, Particle{
			pos:     pos,
			vel:     v2(float32(math.Cos(float64(a)))*s, float32(math.Sin(float64(a)))*s-rand.Float32()*spd*0.5),
			life:    25 + rand.Float32()*25,
			maxLife: 50,
			col:     col,
			size:    float32(S) * (0.8 + rand.Float32()*1.2),
			gravity: grav,
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
//  WORLD
// ─────────────────────────────────────────────────────────────────────────────

func buildWorld() {
	platforms = nil
	// Main ground
	platforms = append(platforms, Platform{rl.Rectangle{X: -400, Y: 575, Width: 3200, Height: 160}, 0})
	// Temple steps
	for i := 0; i < 5; i++ {
		platforms = append(platforms, Platform{
			rl.Rectangle{X: float32(60 + i*44), Y: float32(575 - float32(i+1)*26), Width: float32(280 - i*44), Height: 26}, 2,
		})
	}
	// Floating platforms
	fplats := [][4]float32{
		{380, 462, 112, 16}, {560, 424, 96, 16}, {780, 468, 118, 16},
		{1000, 440, 104, 16}, {1240, 455, 128, 16}, {1480, 430, 108, 16},
		{1700, 468, 130, 16}, {1920, 448, 96, 16},
	}
	for _, fp := range fplats {
		platforms = append(platforms, Platform{rl.Rectangle{X: fp[0], Y: fp[1], Width: fp[2], Height: fp[3]}, 1})
	}
	// Pillar tops
	for i, px2 := range []float32{320, 520, 720, 960, 1180, 1440, 1680, 1900} {
		_ = i
		platforms = append(platforms, Platform{rl.Rectangle{X: px2, Y: 380, Width: 60, Height: 18}, 1})
	}
}

func spawnWave() {
	for i := 0; i < 3+score/300; i++ {
		if i > 5 {
			i = 5
		}
		enemies = append(enemies, Enemy{
			pos: v2(float32(500+i*250+rand.Intn(80)), 520),
			hp:  6, maxHp: 6, dir: -1, state: IDLE,
		})
	}
}

func initGame() {
	player = Player{pos: v2(180, 460), hp: 8, maxHp: 8, stamina: 100, dir: 1, state: IDLE}
	enemies = nil
	particles = nil
	score = 0
	gameTime = 0
	buildWorld()
	spawnWave()
	camera = rl.Camera2D{Offset: v2(SW/2, SH/2), Zoom: 1}
	for i := range bgClouds {
		bgClouds[i] = struct{ x, y, spd float32 }{
			x:   rand.Float32() * 1800,
			y:   30 + rand.Float32()*180,
			spd: 0.08 + rand.Float32()*0.12,
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
//  PLAYER UPDATE
// ─────────────────────────────────────────────────────────────────────────────

func playerRect() rl.Rectangle {
	return rl.Rectangle{X: player.pos.X, Y: player.pos.Y, Width: float32(14 * S), Height: float32(18 * S)}
}
func enemyRect(e *Enemy) rl.Rectangle {
	return rl.Rectangle{X: e.pos.X, Y: e.pos.Y, Width: float32(12 * S), Height: float32(16 * S)}
}
func atkHitbox() rl.Rectangle {
	p := &player
	if p.dir > 0 {
		return rl.Rectangle{X: p.pos.X + float32(14*S), Y: p.pos.Y, Width: float32(20 * S), Height: float32(16 * S)}
	}
	return rl.Rectangle{X: p.pos.X - float32(20*S), Y: p.pos.Y, Width: float32(20 * S), Height: float32(16 * S)}
}

func updatePlayer() {
	p := &player
	if p.atkCD > 0 {
		p.atkCD--
	}
	if p.dodgeCD > 0 {
		p.dodgeCD--
	}
	if p.invTimer > 0 {
		p.invTimer--
	}
	if p.hurtTimer > 0 {
		p.hurtTimer--
	}
	if p.rcTimer > 0 {
		p.rcTimer--
	} else {
		p.rcCount = 0
	}
	p.hairWave = float32(math.Sin(float64(gameTime)*0.08)) * 0.5

	if p.state != DODGING && p.state != ATTACKING {
		p.stamina += 0.35
		if p.stamina > 100 {
			p.stamina = 100
		}
	}
	if p.state == DEAD {
		return
	}
	if p.state == HURT && p.hurtTimer > 0 {
		goto physics
	}

	// Right click
	if rl.IsMouseButtonPressed(rl.MouseRightButton) {
		p.rcCount++
		p.rcTimer = 16
		if p.rcCount >= 2 && p.dodgeCD == 0 && p.stamina >= 28 {
			p.state = DODGING
			p.dodgeTimer = DODGE_DUR
			p.dodgeDir = p.dir
			p.dodgeCD = DODGE_CD
			p.stamina -= 28
			p.rcCount = 0
			spawnFX(v2(p.pos.X+float32(7*S), p.pos.Y+float32(10*S)), pDivine, 14, 5, 0.05)
		} else if p.rcCount == 1 {
			p.state = PARRYING
			p.parryTimer = PARRY_DUR
		}
	}

	// Attack
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && p.state != DODGING && p.state != HURT && p.atkCD == 0 {
		p.state = ATTACKING
		p.atkTimer = ATK_DUR
		p.atkCD = ATK_CD
		spawnFX(atkCenter(), mcSwd, 10, 4.5, 0.08)
		rl.PlaySound(rl.LoadSound("")) // silent - sound optional
		for i := range enemies {
			e := &enemies[i]
			if e.state == DEAD {
				continue
			}
			if rl.CheckCollisionRecs(atkHitbox(), enemyRect(e)) {
				hitEnemy(e, 2)
			}
		}
		shake = 3
	}

	if p.state == PARRYING {
		p.parryTimer--
		if p.parryTimer <= 0 {
			p.state = IDLE
		}
		goto physics
	}
	if p.state == DODGING {
		p.dodgeTimer--
		p.vel.X = p.dodgeDir * DODGE_SPD
		if p.dodgeTimer <= 0 {
			p.state = IDLE
		}
		goto physics
	}
	if p.state == ATTACKING {
		p.atkTimer--
		if p.atkTimer <= 0 {
			p.state = IDLE
		}
	}

	if p.state != ATTACKING || p.atkTimer < ATK_DUR/2 {
		if rl.IsKeyDown(rl.KeyQ) {
			p.vel.X = -PSPEED
			p.dir = -1
			if p.onGround && p.state != ATTACKING {
				p.state = RUNNING
			}
		} else if rl.IsKeyDown(rl.KeyD) {
			p.vel.X = PSPEED
			p.dir = 1
			if p.onGround && p.state != ATTACKING {
				p.state = RUNNING
			}
		} else {
			p.vel.X *= 0.65
			if p.onGround && p.state != ATTACKING && p.state != HURT {
				p.state = IDLE
			}
		}
	}

	if rl.IsKeyPressed(rl.KeySpace) && p.onGround {
		p.vel.Y = JUMP_FORCE
		p.onGround = false
		p.state = JUMPING
		spawnFX(v2(p.pos.X+float32(7*S), p.pos.Y+float32(17*S)), mcGold, 8, 3, 0.1)
	}

physics:
	p.vel.Y += GRAVITY
	if p.vel.Y > MAX_FALL {
		p.vel.Y = MAX_FALL
	}
	if !p.onGround && p.vel.Y > 1 && p.state != DODGING {
		p.state = FALLING
	}

	p.pos.X += p.vel.X
	p.pos.Y += p.vel.Y

	p.onGround = false
	pr := playerRect()
	for _, pl := range platforms {
		if rl.CheckCollisionRecs(pr, pl.rect) {
			if p.vel.Y >= 0 && p.pos.Y+float32(18*S) <= pl.rect.Y+pl.rect.Height+14 {
				p.pos.Y = pl.rect.Y - float32(18*S)
				p.vel.Y = 0
				p.onGround = true
				if p.state == FALLING || p.state == JUMPING {
					p.state = IDLE
				}
			}
		}
	}
	if p.pos.X < -300 {
		p.pos.X = -300
	}
	if p.pos.X > 2400 {
		p.pos.X = 2400
	}
	if p.pos.Y > 720 {
		p.hp--
		p.pos = v2(180, 400)
		p.vel = v2(0, 0)
		shake = 8
	}
	if p.hp <= 0 {
		p.state = DEAD
	}

	// Animation
	p.animTick++
	aspd := 9
	switch p.state {
	case RUNNING:
		aspd = 5
	case ATTACKING:
		aspd = 4
	case PARRYING:
		aspd = 5
	}
	if p.animTick >= aspd {
		p.animTick = 0
		p.animFrame = (p.animFrame + 1) % 8
	}

	// Camera
	camera.Target = v2(p.pos.X+float32(7*S), p.pos.Y+float32(9*S))
	if shake > 0 {
		camera.Offset = v2(SW/2+(rand.Float32()*shake*2-shake), SH/2+(rand.Float32()*shake*2-shake))
		shake -= 0.9
	} else {
		shake = 0
		camera.Offset = v2(SW/2, SH/2)
	}
}

func atkCenter() rl.Vector2 {
	p := &player
	ox := float32(18 * S)
	if p.dir < 0 {
		ox = -float32(6 * S)
	}
	return v2(p.pos.X+ox, p.pos.Y+float32(7*S))
}

// ─────────────────────────────────────────────────────────────────────────────
//  ENEMY UPDATE
// ─────────────────────────────────────────────────────────────────────────────

func hitEnemy(e *Enemy, dmg int) {
	if e.state == DEAD {
		return
	}
	e.hp -= dmg
	e.hurtTimer = 14
	e.state = HURT
	spawnFX(v2(e.pos.X+float32(6*S), e.pos.Y+float32(6*S)), pBlood, 12, 4, 0.15)
	spawnFX(v2(e.pos.X+float32(6*S), e.pos.Y+float32(6*S)), pBlood2, 6, 6, 0.05)
	shake = 2.5
	if e.hp <= 0 {
		e.state = DEAD
		score += 120
		spawnFX(v2(e.pos.X+float32(6*S), e.pos.Y+float32(5*S)), mcGold, 20, 6, 0.04)
		spawnFX(v2(e.pos.X+float32(6*S), e.pos.Y+float32(5*S)), mcGoldHL, 10, 8, 0.02)
	}
}

func updateEnemies() {
	p := &player
	for i := range enemies {
		e := &enemies[i]
		if e.state == DEAD {
			e.deathTimer++
			continue
		}
		if e.atkCD > 0 {
			e.atkCD--
		}
		if e.hurtTimer > 0 {
			e.hurtTimer--
			goto ephysics
		}

		{
			dx := p.pos.X - e.pos.X
			dist := float32(math.Abs(float64(dx)))
			if dist < EAGGRO {
				if dx > 0 {
					e.dir = 1
				} else {
					e.dir = -1
				}
				if dist > EATK_RANGE {
					e.vel.X = e.dir * ESPD
					e.state = RUNNING
				} else {
					e.vel.X = 0
					e.state = IDLE
					if e.atkCD == 0 {
						e.atkCD = EATK_CD
						if p.state == PARRYING && p.parryTimer > PARRY_DUR-PARRY_WIN {
							spawnFX(v2(p.pos.X+float32(7*S), p.pos.Y+float32(9*S)), mcGold, 22, 7, 0.03)
							hitEnemy(e, 4)
							shake = 6
						} else if p.state != DODGING && p.invTimer == 0 {
							p.hp--
							p.hurtTimer = 16
							p.state = HURT
							p.invTimer = 44
							kd := float32(1)
							if dx > 0 {
								kd = -1
							}
							p.vel.X = kd * 5.5
							p.vel.Y = -4.5
							shake = 6
							spawnFX(v2(p.pos.X+float32(7*S), p.pos.Y+float32(8*S)), pBlood, 14, 5, 0.12)
						}
					}
				}
			} else {
				e.vel.X *= 0.75
				e.state = IDLE
			}
		}

	ephysics:
		e.vel.Y += GRAVITY
		if e.vel.Y > MAX_FALL {
			e.vel.Y = MAX_FALL
		}
		e.pos.X += e.vel.X
		e.pos.Y += e.vel.Y
		er := enemyRect(e)
		for _, pl := range platforms {
			if rl.CheckCollisionRecs(er, pl.rect) {
				if e.vel.Y >= 0 && e.pos.Y+float32(16*S) <= pl.rect.Y+pl.rect.Height+14 {
					e.pos.Y = pl.rect.Y - float32(16*S)
					e.vel.Y = 0
				}
			}
		}
		e.animTick++
		aspd := 8
		if e.state == RUNNING {
			aspd = 4
		}
		if e.animTick >= aspd {
			e.animTick = 0
			e.animFrame = (e.animFrame + 1) % 8
		}
	}

	allDead := true
	for _, e := range enemies {
		if e.state != DEAD || e.deathTimer < 70 {
			allDead = false
			break
		}
	}
	if len(enemies) == 0 || allDead {
		enemies = nil
		spawnWave()
	}
}

// ─────────────────────────────────────────────────────────────────────────────
//  PARTICLES
// ─────────────────────────────────────────────────────────────────────────────

func updateParticles() {
	alive := particles[:0]
	for _, pt := range particles {
		pt.pos.X += pt.vel.X
		pt.pos.Y += pt.vel.Y
		pt.vel.Y += pt.gravity
		pt.life--
		if pt.life > 0 {
			alive = append(alive, pt)
		}
	}
	particles = alive
}

func drawParticles() {
	for _, pt := range particles {
		a := uint8(pt.life / pt.maxLife * 255)
		rl.DrawRectangleV(pt.pos, v2(pt.size, pt.size), rgba(pt.col.R, pt.col.G, pt.col.B, a))
	}
}

// ─────────────────────────────────────────────────────────────────────────────
//  BACKGROUND (maps)
// ─────────────────────────────────────────────────────────────────────────────

func drawBackground() {
	// Sky gradient
	for i := 0; i < 30; i++ {
		t := float32(i) / 29
		r := lerp8(mcSkyDeep.R, mcSkyHoriz.R, t)
		g := lerp8(mcSkyDeep.G, mcSkyHoriz.G, t)
		b := lerp8(mcSkyDeep.B, mcSkyHoriz.B, t)
		rl.DrawRectangle(-500, int32(float32(i)*SH/30), SW+1000, int32(SH/30)+2, rgb(r, g, b))
	}

	// Stars (many, layered)
	for i := 0; i < 80; i++ {
		sx := int32(-300 + i*29 + (i*17)%200)
		sy := int32(8 + (i*41)%170)
		twinkle := uint8(100 + int((gameTime/3+i*7)%28)*5)
		sz := int32(1)
		if i%7 == 0 {
			sz = 2
		}
		rl.DrawRectangle(sx, sy, sz, sz, rgba(200, 210, 255, twinkle))
	}

	// Large divine moon
	moonX := int32(950)
	moonY := int32(85)
	rl.DrawCircle(moonX, moonY, 62, rgba(240, 230, 190, 35))
	rl.DrawCircle(moonX, moonY, 54, rgba(245, 235, 200, 70))
	rl.DrawCircle(moonX, moonY, 46, rgba(250, 240, 210, 130))
	rl.DrawCircle(moonX, moonY, 38, rgba(255, 248, 220, 200))
	// moon craters
	rl.DrawCircle(moonX-12, moonY+8, 7, rgba(235, 225, 195, 200))
	rl.DrawCircle(moonX+14, moonY-10, 5, rgba(235, 225, 195, 200))
	rl.DrawCircle(moonX+5, moonY+15, 4, rgba(235, 225, 195, 200))
	// moon glow halo
	for r := float32(64); r < 100; r += 6 {
		a := uint8((100 - r) * 2)
		if a > 30 {
			a = 30
		}
		rl.DrawCircleLines(moonX, moonY, r, rgba(255, 240, 180, a))
	}

	// Distant mountain silhouettes
	drawMountains()

	// Far temple silhouettes (3 layers of depth)
	drawFarTemple(-150, 295, 0.55)
	drawFarTemple(560, 258, 0.48)
	drawFarTemple(1100, 275, 0.52)
	drawFarTemple(1700, 260, 0.46)

	// Moving clouds
	for i := range bgClouds {
		c := &bgClouds[i]
		c.x += c.spd
		if c.x > 2800 {
			c.x = -360
			c.y = 30 + rand.Float32()*180
		}
		drawCloud(c.x, c.y, 1.0+float32(i%3)*0.12)
	}

	// Floating divine particles in sky
	for i := 0; i < 12; i++ {
		t := float32(gameTime)*0.01 + float32(i)*0.8
		fpx := int32(-100 + i*180 + int(float32(i*50)*float32(math.Sin(float64(t)))))
		fpy := int32(60 + i*22 + int(20*float32(math.Cos(float64(t)*1.3))))
		a := uint8(40 + int(30*math.Abs(math.Sin(float64(t)*2))))
		rl.DrawRectangle(fpx, fpy, 2, 2, rgba(mcGold.R, mcGold.G, mcGold.B, a))
	}
}

func drawCloud(cx, cy, scale float32) {
	sz1 := 18 * scale
	sz2 := 14 * scale
	sz3 := 12 * scale
	rlx := int32(cx)
	fly := int32(cy)
	rl.DrawCircle(rlx, fly, sz1, rgba(255, 255, 255, 220))
	rl.DrawCircle(rlx+int32(12*scale), fly-int32(5*scale), sz2, rgba(248, 248, 250, 220))
	rl.DrawCircle(rlx-int32(12*scale), fly-int32(4*scale), sz3, rgba(242, 242, 245, 210))
	rl.DrawCircle(rlx+int32(7*scale), fly+int32(3*scale), sz3, rgba(245, 245, 248, 200))
}

func lerp8(a, b uint8, t float32) uint8 {
	return uint8(float32(a) + (float32(b)-float32(a))*t)
}

func drawMountains() {
	// Far mountains (silhouette)
	col := rgba(18, 10, 40, 220)
	pts := []int32{
		-400, 380, -200, 290, -50, 340, 100, 270, 280, 310, 420, 255,
		580, 300, 700, 240, 850, 280, 1000, 220, 1150, 265, 1320, 235,
		1480, 270, 1620, 230, 1780, 260, 1950, 240, 2100, 270,
		2300, 290, 2500, 340, 2600, 380,
	}
	// Fill mountain shape
	for i := 0; i < len(pts)-2; i += 2 {
		x1, y1 := pts[i], pts[i+1]
		x2, y2 := pts[i+2], pts[i+3]
		rl.DrawTriangle(
			v2(float32(x1), float32(y1)),
			v2(float32(x2), float32(y2)),
			v2(float32(x2), 600),
			col,
		)
		rl.DrawTriangle(
			v2(float32(x1), float32(y1)),
			v2(float32(x2), 600),
			v2(float32(x1), 600),
			col,
		)
	}
}

func drawFarTemple(ox, oy int32, scale float32) {
	col := rgba(28, 16, 55, 210)
	w := int32(float32(140) * scale)
	h := int32(float32(90) * scale)
	colW := int32(float32(10) * scale)
	// Base
	rl.DrawRectangle(ox, oy+h, w, int32(float32(14)*scale), col)
	// Pediment
	rl.DrawTriangle(
		v2(float32(ox), float32(oy+int32(float32(22)*scale))),
		v2(float32(ox+w), float32(oy+int32(float32(22)*scale))),
		v2(float32(ox+w/2), float32(oy)),
		col,
	)
	// Frieze
	rl.DrawRectangle(ox, oy+int32(float32(22)*scale), w, int32(float32(12)*scale), col)
	// Columns
	nCols := int(float32(5) * scale)
	if nCols < 3 {
		nCols = 3
	}
	gap := w / int32(nCols+1)
	for i := 0; i <= nCols; i++ {
		rl.DrawRectangle(ox+int32(i)*gap, oy+int32(float32(34)*scale), colW, h-int32(float32(34)*scale), col)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
//  PLATFORM DRAWING (rich marble / stone)
// ─────────────────────────────────────────────────────────────────────────────

func drawPlatforms() {
	for _, pl := range platforms {
		r := pl.rect
		rx, ry, rw, rh := int32(r.X), int32(r.Y), int32(r.Width), int32(r.Height)
		switch pl.kind {

		case 0: // Ground
			// Deep stone base
			rl.DrawRectangle(rx, ry+6, rw, rh-6, mcStoneDk)
			// Mid stone layer
			rl.DrawRectangle(rx, ry+3, rw, 6, mcMarbSh)
			// Marble surface
			rl.DrawRectangle(rx, ry, rw, 5, mcMarb)
			// Highlight top edge
			rl.DrawRectangle(rx, ry, rw, 2, mcMarbHL)
			// Gold trim line
			rl.DrawRectangle(rx, ry, rw, 1, mcGold)
			// Tile joints every 48px
			for tx := rx; tx < rx+rw; tx += 48 {
				rl.DrawRectangle(tx, ry+2, 1, rh-2, mcMarbDk)
			}
			// Inset tile pattern
			for tx := rx + 4; tx < rx+rw-4; tx += 48 {
				for ty := ry + 5; ty < ry+20; ty += 8 {
					rl.DrawRectangle(tx, int32(ty), 40, 1, mcMarbMid)
				}
			}
			// Worn edge details
			for tx := rx; tx < rx+rw; tx += 24 {
				rl.DrawRectangle(tx, ry+4, 2, 2, mcGoldDk)
			}

		case 1: // Pillar top / floating slab
			// Body
			rl.DrawRectangle(rx, ry, rw, rh, mcMarb)
			// Highlight
			rl.DrawRectangle(rx, ry, rw, 3, mcMarbHL)
			// Bottom shadow
			rl.DrawRectangle(rx, ry+rh-3, rw, 3, mcMarbSh)
			// Gold trim
			rl.DrawRectangle(rx, ry, rw, 1, mcGold)
			rl.DrawRectangle(rx, ry+rh-1, rw, 1, mcGoldDk)
			// Capital overhang
			rl.DrawRectangle(rx-3, ry, 3, rh, mcMarb)
			rl.DrawRectangle(rx+rw, ry, 3, rh, mcMarb)
			rl.DrawRectangle(rx-3, ry, 3, 2, mcMarbHL)
			rl.DrawRectangle(rx+rw, ry, 3, 2, mcMarbHL)
			// Pillar shaft (visual, non-collidable)
			shaftX := rx + rw/2 - 7
			rl.DrawRectangle(shaftX, ry+rh, 14, 200, mcMarbMid)
			rl.DrawRectangle(shaftX+2, ry+rh, 2, 200, mcMarbHL)
			rl.DrawRectangle(shaftX+10, ry+rh, 2, 200, mcMarbSh)
			// Fluting lines
			for f := 0; f < 3; f++ {
				rl.DrawRectangle(shaftX+int32(f*4)+1, ry+rh, 1, 200, mcMarbSh)
			}

		case 2: // Temple step
			rl.DrawRectangle(rx, ry, rw, rh, mcMarb)
			rl.DrawRectangle(rx, ry, rw, 2, mcMarbHL)
			rl.DrawRectangle(rx, ry+rh-2, rw, 2, mcMarbSh)
			rl.DrawRectangle(rx, ry, 1, rh, mcMarbHL)
			rl.DrawRectangle(rx, ry, rw, 1, mcGold)
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
//  DRAW JOUEUR  (24×28 sprite, multi-frame)
// ─────────────────────────────────────────────────────────────────────────────

func drawPlayer() {
	p := &player
	bx := int32(p.pos.X) - S*2 // slight offset for wider sprite
	by := int32(p.pos.Y) - S*2
	flip := p.dir < 0
	c := SprCtx{bx, by, flip, 24}

	// ── Invincibility flicker ────────────────────────────────────────────────
	if p.invTimer > 0 && (p.invTimer/3)%2 == 1 {
		return
	}

	// ── Divine aura (parry) ──────────────────────────────────────────────────
	if p.state == PARRYING {
		ratio := float32(p.parryTimer) / PARRY_DUR
		a := uint8(ratio * 160)
		rl.DrawRectangle(bx-S*3, by-S*2, 24*S+S*6, 28*S+S*4, rgba(mcGold.R, mcGold.G, mcGold.B, a))
		// Sparkles
		for i := 0; i < 6; i++ {
			t := float64(gameTime)*0.15 + float64(i)*1.05
			sx2 := bx + int32(float64(14*S)+float64(22*S)*math.Cos(t))
			sy2 := by + int32(float64(14*S)+float64(14*S)*math.Sin(t))
			rl.DrawRectangle(sx2, sy2, S, S, rgba(mcGoldHL.R, mcGoldHL.G, mcGoldHL.B, a))
		}
	}

	// ── HAIR (flowing, animated wave) ───────────────────────────────────────
	hairPts := [][2]int32{
		{8, 1}, {9, 1}, {10, 1}, {11, 1}, {12, 1}, {13, 1}, {14, 1},
		{7, 2}, {8, 2}, {13, 2}, {14, 2}, {15, 2},
		{6, 3}, {7, 3}, {15, 3}, {16, 3},
		{6, 4}, {16, 4},
	}
	for _, pt := range hairPts {
		c.P(pt[0], pt[1], mcHair)
	}
	// Hair highlights
	c.P(9, 1, mcHairHL)
	c.P(10, 1, mcHairHL)
	c.P(11, 1, mcHairHL)
	c.P(8, 2, mcHairHL)
	// Flowing strand (animated)
	strandOff := int32(p.hairWave * 1.5)
	c.P(16+strandOff, 3, mcHair)
	c.P(17+strandOff, 4, mcHairDk)
	c.P(16, 5, mcHairDk)
	c.P(17, 5, mcHairDk)

	// Crown gems
	c.P(10, 1, mcGoldHL)
	c.P(12, 1, mcGold)
	c.P(14, 1, mcGoldHL)

	// ── FACE  ────────────────────────────────────────────────────────────────
	facePts := [][2]int32{
		{8, 3}, {9, 3}, {10, 3}, {11, 3}, {12, 3}, {13, 3},
		{8, 4}, {9, 4}, {10, 4}, {11, 4}, {12, 4}, {13, 4},
		{8, 5}, {13, 5},
		{8, 6}, {9, 6}, {10, 6}, {11, 6}, {12, 6}, {13, 6},
		{9, 7}, {10, 7}, {11, 7}, {12, 7},
	}
	for _, pt := range facePts {
		c.P(pt[0], pt[1], mcSkin)
	}
	// Face shadow
	c.P(13, 3, mcSkinMd)
	c.P(13, 4, mcSkinMd)
	c.P(13, 5, mcSkinMd)
	c.P(13, 6, mcSkinMd)
	// Highlight
	c.P(9, 3, mcSkinHL)
	c.P(9, 4, mcSkinHL)
	// Eyes (golden divine)
	c.P(9, 4, mcGold)
	c.P(10, 4, mcGoldDk) // left eye
	c.P(12, 4, mcGold)
	c.P(11, 4, mcGoldDk) // right eye
	eyeGlow := uint8(120 + int(50*math.Abs(math.Sin(float64(gameTime)*0.07))))
	c.PA(9, 3, mcGoldHL, eyeGlow)
	c.PA(12, 3, mcGoldHL, eyeGlow)
	// Nose
	c.P(11, 5, mcSkinMd)
	// Mouth
	c.P(10, 6, mcSkinDk)
	c.P(11, 6, rgb(195, 105, 82))
	c.P(12, 6, mcSkinMd)
	// Ear
	c.P(8, 5, mcSkinMd)
	c.P(7, 5, mcSkinDk)
	// Neck
	c.P(10, 8, mcSkin)
	c.P(11, 8, mcSkin)
	c.P(10, 9, mcSkinMd)
	c.P(11, 9, mcSkinMd)

	// ── PAULDRONS (gold shoulder armor) ─────────────────────────────────────
	c.P(6, 10, mcGold)
	c.P(7, 10, mcGoldHL)
	c.P(6, 11, mcGoldMd)
	c.P(17, 10, mcGold)
	c.P(16, 10, mcGoldHL)
	c.P(17, 11, mcGoldMd)
	c.P(5, 10, mcGoldDk)
	c.P(18, 10, mcGoldDk)

	// ── BODY (layered crimson robe with gold trim) ───────────────────────────
	bodyPts := [][2]int32{
		{7, 10}, {8, 10}, {9, 10}, {10, 10}, {11, 10}, {12, 10}, {13, 10}, {14, 10}, {15, 10}, {16, 10},
		{6, 11}, {7, 11}, {8, 11}, {9, 11}, {10, 11}, {11, 11}, {12, 11}, {13, 11}, {14, 11}, {15, 11}, {16, 11}, {17, 11},
		{6, 12}, {7, 12}, {8, 12}, {9, 12}, {10, 12}, {11, 12}, {12, 12}, {13, 12}, {14, 12}, {15, 12}, {16, 12}, {17, 12},
		{7, 13}, {8, 13}, {9, 13}, {10, 13}, {11, 13}, {12, 13}, {13, 13}, {14, 13}, {15, 13}, {16, 13},
		{8, 14}, {9, 14}, {10, 14}, {11, 14}, {12, 14}, {13, 14}, {14, 14}, {15, 14},
	}
	for _, pt := range bodyPts {
		c.P(pt[0], pt[1], mcCrim)
	}
	// Shadow side
	for _, pt := range [][2]int32{{15, 11}, {16, 11}, {17, 11}, {15, 12}, {16, 12}, {17, 12}, {15, 13}, {16, 13}, {14, 14}, {15, 14}} {
		c.P(pt[0], pt[1], mcCrimMd)
	}
	// Dark crease
	for _, pt := range [][2]int32{{16, 12}, {17, 12}} {
		c.P(pt[0], pt[1], mcCrimDk)
	}
	// Highlight
	c.P(8, 10, mcCrimHL)
	c.P(7, 11, mcCrimHL)
	c.P(7, 12, mcCrimHL)
	// Gold trim edges
	c.P(7, 10, mcGold)
	c.P(16, 10, mcGold)
	c.P(6, 11, mcGold)
	c.P(17, 11, mcGold)
	c.P(8, 14, mcGold)
	c.P(15, 14, mcGold)
	// Belt (gold, ornate)
	for bx2 := int32(8); bx2 <= 15; bx2++ {
		c.P(bx2, 13, mcGold)
	}
	c.P(11, 13, mcGoldHL)
	c.P(12, 13, mcGoldHL) // belt buckle

	// Robe fold lines
	c.P(10, 11, mcCrimMd)
	c.P(10, 12, mcCrimMd)
	c.P(13, 11, mcCrimMd)
	c.P(13, 12, mcCrimMd)

	// ── ARMS (animated) ─────────────────────────────────────────────────────
	var armSwing int32
	if p.state == RUNNING {
		armSwing = int32(math.Sin(float64(gameTime)*0.25) * 1.8)
	}
	if p.state == JUMPING {
		armSwing = -2
	}
	if p.state == FALLING {
		armSwing = 2
	}

	// Left arm
	c.P(5, 11+armSwing, mcSkin)
	c.P(5, 12+armSwing, mcSkin)
	c.P(5, 13+armSwing, mcSkin)
	c.P(4, 13+armSwing, mcSkin) // hand
	c.P(5, 11+armSwing, mcSkinHL)
	// Right arm
	c.P(18, 11-armSwing, mcSkin)
	c.P(18, 12-armSwing, mcSkin)
	c.P(18, 13-armSwing, mcSkin)
	c.P(19, 13-armSwing, mcSkin)
	c.P(18, 11-armSwing, mcSkinHL)

	// ── LEGS (animated) ─────────────────────────────────────────────────────
	var leg1, leg2 int32
	if p.state == RUNNING {
		phase := float64(gameTime) * 0.18
		leg1 = int32(math.Sin(phase) * 2.5)
		leg2 = int32(math.Sin(phase+math.Pi) * 2.5)
	}
	if p.state == JUMPING {
		leg1 = -2
		leg2 = -2
	}
	if p.state == FALLING {
		leg1 = 2
		leg2 = 2
	}

	// Left leg
	c.P(9, 15, mcCrimMd)
	c.P(9, 16+leg1, mcSkin)
	c.P(9, 17+leg1, mcSkin)
	c.P(9, 18+leg1, mcSkinMd)
	c.P(8, 19+leg1, mcRust)
	c.P(9, 19+leg1, mcRust)
	c.P(10, 19+leg1, mcRust)  // sandal
	c.P(7, 19+leg1, mcRustDk) // sandal strap
	// Right leg
	c.P(13, 15, mcCrimMd)
	c.P(13, 16+leg2, mcSkin)
	c.P(13, 17+leg2, mcSkin)
	c.P(13, 18+leg2, mcSkinMd)
	c.P(12, 19+leg2, mcRust)
	c.P(13, 19+leg2, mcRust)
	c.P(14, 19+leg2, mcRust)
	c.P(15, 19+leg2, mcRustDk)

	// ── SWORD & SCABBARD ─────────────────────────────────────────────────────
	drawPlayerSword(c, p)
}

func drawPlayerSword(c SprCtx, p *Player) {
	if p.state == ATTACKING {
		// Smooth sweep based on attack progress
		progress := float32(ATK_DUR-p.atkTimer) / ATK_DUR
		bladeX := int32(20 - progress*9)
		bladeY := int32(progress * 1.5)

		// Guard
		c.P(bladeX-1, 12-bladeY, mcGold)
		c.P(bladeX-1, 13-bladeY, mcGold)
		c.P(bladeX-1, 14-bladeY, mcGoldMd)
		c.P(bladeX-1, 11-bladeY, mcGold)
		// Blade (long, tapered)
		c.P(bladeX, 11-bladeY, mcSwdHL)
		c.P(bladeX+1, 10-bladeY, mcSwd)
		c.P(bladeX+2, 9-bladeY, mcSwd)
		c.P(bladeX+3, 8-bladeY, mcSwdMd)
		c.P(bladeX+4, 7-bladeY, mcSwdMd)
		c.P(bladeX+5, 6-bladeY, mcSwdDk)
		c.P(bladeX+6, 5-bladeY, mcSwdDk) // tip
		// Edge glow
		for i := int32(0); i < 6; i++ {
			a := uint8(120 - i*15)
			if a > 0 {
				c.PA(bladeX+i, 11-i-bladeY, mcSwdHL, a)
			}
		}
		// Slash trail effect
		for i := int32(1); i <= 5; i++ {
			a := uint8(float32(80) * float32(5-i) / 5.0)
			c.PA(bladeX+i, 11-i/2-bladeY, mcSwd, a)
			c.PA(bladeX, 11+i/2-bladeY, mcSwd, a)
		}
		// Handle
		c.P(bladeX-2, 13-bladeY, rgb(88, 55, 25))
		c.P(bladeX-3, 13-bladeY, rgb(70, 42, 18))
	} else {
		// Resting pose - sword at waist
		// Scabbard
		c.P(16, 13, mcRust)
		c.P(17, 14, mcRustDk)
		c.P(18, 15, mcRustDk)
		c.P(18, 16, mcRust)
		c.P(16, 12, mcGoldDk) // scabbard top
		// Handle (visible at hip)
		c.P(18, 12, rgb(88, 55, 25))
		c.P(19, 12, mcGold) // pommel
		c.P(17, 12, mcGold) // guard
		// Blade tip peeking
		c.P(18, 17, mcSwdMd)
		c.P(19, 18, mcSwd)
		c.P(20, 18, mcSwdHL)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
//  DRAW ENEMY  (Undead Greek Soldier - 20×24 sprite)
// ─────────────────────────────────────────────────────────────────────────────

func drawEnemy(e *Enemy) {
	if e.state == DEAD && e.deathTimer > 50 {
		return
	}
	bx := int32(e.pos.X) - S
	by := int32(e.pos.Y)
	flip := e.dir < 0
	c := SprCtx{bx, by, flip, 20}
	f := e.animFrame

	alpha := uint8(255)
	if e.state == DEAD {
		ratio := float32(e.deathTimer) / 50.0
		if ratio > 1 {
			ratio = 1
		}
		alpha = uint8((1 - ratio) * 255)
	}

	col := func(base rl.Color) rl.Color { return rgba(base.R, base.G, base.B, alpha) }

	// Hurt flash
	if e.hurtTimer > 0 && (e.hurtTimer/2)%2 == 1 {
		rl.DrawRectangle(bx, by, 20*S, 20*S, rgba(255, 60, 60, 120))
		return
	}

	// ── HELMET (skull-shaped bronze) ────────────────────────────────────────
	helmetPts := [][2]int32{
		{5, 0}, {6, 0}, {7, 0}, {8, 0}, {9, 0}, {10, 0}, {11, 0}, {12, 0},
		{4, 1}, {5, 1}, {12, 1}, {13, 1},
		{3, 2}, {4, 2}, {13, 2}, {14, 2},
		{3, 3}, {14, 3},
		{3, 4}, {4, 4}, {13, 4}, {14, 4},
	}
	for _, pt := range helmetPts {
		c.P(pt[0], pt[1], col(pBone))
	}
	// Fill top
	for _, pt := range [][2]int32{
		{6, 1}, {7, 1}, {8, 1}, {9, 1}, {10, 1}, {11, 1},
		{5, 2}, {6, 2}, {7, 2}, {8, 2}, {9, 2}, {10, 2}, {11, 2}, {12, 2},
		{4, 3}, {5, 3}, {6, 3}, {7, 3}, {8, 3}, {9, 3}, {10, 3}, {11, 3}, {12, 3}, {13, 3},
		{5, 4}, {6, 4}, {7, 4}, {8, 4}, {9, 4}, {10, 4}, {11, 4}, {12, 4},
	} {
		c.P(pt[0], pt[1], col(pBoneMd))
	}
	// Helmet highlights
	c.P(6, 1, col(pBoneHL))
	c.P(7, 1, col(pBoneHL))
	c.P(8, 0, col(pBoneHL))
	// Helmet shadow
	c.P(12, 2, col(pBoneDk))
	c.P(13, 3, col(pBoneDk))
	c.P(12, 4, col(pBoneDk))

	// Helmet crest (blood red horsehair)
	for _, pt := range [][2]int32{{7, 0}, {8, 0}, {9, 0}, {7, -1}, {8, -1}, {9, -1}} {
		if pt[1] >= 0 {
			c.P(pt[0], pt[1], col(rgb(165, 28, 28)))
		}
	}
	c.P(8, 0, col(rgb(200, 42, 42)))
	// crest feathers
	for i := int32(0); i < 5; i++ {
		sway := int32(float64(gameTime)*0.15*float64(i%2*2-1)) / 3
		c.P(7+i, -1+sway, col(rgb(185, 35, 35)))
	}

	// ── SKULL FACE ───────────────────────────────────────────────────────────
	faceFull := [][2]int32{
		{4, 5}, {5, 5}, {6, 5}, {7, 5}, {8, 5}, {9, 5}, {10, 5}, {11, 5}, {12, 5}, {13, 5},
		{4, 6}, {5, 6}, {6, 6}, {7, 6}, {8, 6}, {9, 6}, {10, 6}, {11, 6}, {12, 6}, {13, 6},
		{4, 7}, {5, 7}, {6, 7}, {7, 7}, {8, 7}, {9, 7}, {10, 7}, {11, 7}, {12, 7}, {13, 7},
		{4, 8}, {13, 8},
		{4, 9}, {5, 9}, {6, 9}, {7, 9}, {8, 9}, {9, 9}, {10, 9}, {11, 9}, {12, 9}, {13, 9},
	}
	for _, pt := range faceFull {
		c.P(pt[0], pt[1], col(pBone))
	}
	c.P(5, 5, col(pBoneHL))
	c.P(6, 5, col(pBoneHL))
	c.P(5, 6, col(pBoneHL))
	c.P(12, 6, col(pBoneDk))
	c.P(13, 6, col(pBoneDk))
	c.P(12, 7, col(pBoneDk))

	// Eye sockets (glowing purple)
	glowPulse := uint8(float32(alpha) * float32(0.6+0.4*math.Abs(math.Sin(float64(gameTime)*0.08+float64(bx)*0.01))))
	eyeCol := rgba(pEyeGlw.R, pEyeGlw.G, pEyeGlw.B, glowPulse)
	eyeHL := rgba(pEyeGlw2.R, pEyeGlw2.G, pEyeGlw2.B, glowPulse)
	// Left socket
	c.P(5, 6, eyeCol)
	c.P(6, 6, eyeCol)
	c.P(5, 7, eyeCol)
	c.P(6, 7, eyeCol)
	c.P(5, 6, eyeHL) // inner glow
	// Right socket
	c.P(11, 6, eyeCol)
	c.P(12, 6, eyeCol)
	c.P(11, 7, eyeCol)
	c.P(12, 7, eyeCol)
	c.P(11, 6, eyeHL)

	// Nasal bone ridge
	c.P(8, 7, col(pBoneDk))
	c.P(9, 7, col(pBoneDk))
	// Teeth (jaw)
	for _, pt := range [][2]int32{{5, 9}, {7, 9}, {9, 9}, {11, 9}} {
		c.P(pt[0], pt[1], col(pBoneHL))
	}
	for _, pt := range [][2]int32{{6, 9}, {8, 9}, {10, 9}, {12, 9}} {
		c.P(pt[0], pt[1], col(pBoneDk))
	}

	// ── BODY ARMOR (rusted bronze cuirass) ───────────────────────────────────
	bronzeHL := col(rgb(148, 118, 72))
	bronze := col(rgb(110, 82, 45))
	bronzeMd := col(rgb(80, 55, 28))
	bronzeDk := col(rgb(52, 35, 15))
	bodyArmor := [][2]int32{
		{4, 10}, {5, 10}, {6, 10}, {7, 10}, {8, 10}, {9, 10}, {10, 10}, {11, 10}, {12, 10}, {13, 10},
		{3, 11}, {4, 11}, {5, 11}, {6, 11}, {7, 11}, {8, 11}, {9, 11}, {10, 11}, {11, 11}, {12, 11}, {13, 11}, {14, 11},
		{3, 12}, {4, 12}, {5, 12}, {6, 12}, {7, 12}, {8, 12}, {9, 12}, {10, 12}, {11, 12}, {12, 12}, {13, 12}, {14, 12},
		{4, 13}, {5, 13}, {6, 13}, {7, 13}, {8, 13}, {9, 13}, {10, 13}, {11, 13}, {12, 13}, {13, 13},
	}
	for _, pt := range bodyArmor {
		c.P(pt[0], pt[1], bronze)
	}
	// Armor highlight
	c.P(5, 10, bronzeHL)
	c.P(4, 11, bronzeHL)
	c.P(4, 12, bronzeHL)
	c.P(5, 10, bronzeHL)
	// Armor shadow
	c.P(13, 11, bronzeDk)
	c.P(14, 11, bronzeDk)
	c.P(13, 12, bronzeDk)
	c.P(14, 12, bronzeDk)
	// Muscle cuirass lines
	c.P(8, 11, bronzeMd)
	c.P(9, 11, bronzeMd)
	c.P(8, 12, bronzeMd)
	c.P(9, 12, bronzeMd)
	// Pteryges (leather strips at waist)
	for strip := int32(0); strip < 5; strip++ {
		stripX := int32(5) + strip*2
		c.P(stripX, 14, col(rgb(72, 52, 28)))
		c.P(stripX, 15, col(rgb(60, 42, 22)))
	}

	// ── ARMS ─────────────────────────────────────────────────────────────────
	var armOff int32
	if e.state == RUNNING {
		armOff = int32(math.Sin(float64(gameTime)*0.22+float64(f)*0.4) * 1.4)
	}
	// Left arm (bone)
	c.P(2, 11+armOff, col(pBoneMd))
	c.P(2, 12+armOff, col(pBone))
	c.P(2, 13+armOff, col(pBone))
	c.P(1, 13+armOff, col(pBoneDk)) // hand/fist
	// Right arm (weapon arm)
	c.P(15, 11-armOff, col(pBoneMd))
	c.P(15, 12-armOff, col(pBone))
	c.P(15, 13-armOff, col(pBone))
	c.P(16, 13-armOff, col(pBoneDk))

	// ── SPEAR ─────────────────────────────────────────────────────────────────
	spearCol := col(rgb(158, 128, 88))
	spearDk := col(rgb(108, 82, 52))
	spearHead := col(rgb(168, 148, 112))
	// Shaft
	for sy := int32(6); sy <= 20; sy++ {
		c.P(17, sy, spearCol)
	}
	c.P(16, 6, spearDk)
	// Tip
	c.P(17, 5, spearHead)
	c.P(17, 4, col(pBoneHL))
	c.P(18, 5, spearDk)
	// Spearhead wings
	c.P(16, 6, spearHead)
	c.P(18, 6, spearDk)
	// Butt cap
	c.P(17, 21, col(rgb(80, 65, 40)))

	// ── LEGS ──────────────────────────────────────────────────────────────────
	var l1, l2 int32
	if e.state == RUNNING {
		phase := float64(gameTime) * 0.18
		l1 = int32(math.Sin(phase) * 2.5)
		l2 = int32(math.Sin(phase+math.Pi) * 2.5)
	}
	// Greaves (lower leg armor)
	greave := col(rgb(100, 78, 45))
	greaveHL := col(rgb(138, 108, 65))
	// Left leg
	c.P(6, 16+l1, col(pBoneMd))
	c.P(6, 17+l1, greave)
	c.P(6, 18+l1, greave)
	c.P(5, 17+l1, greaveHL)
	c.P(5, 19+l1, col(pRust))
	c.P(6, 19+l1, col(pRust))
	c.P(7, 19+l1, col(pRust))
	// Right leg
	c.P(10, 16+l2, col(pBoneMd))
	c.P(10, 17+l2, greave)
	c.P(10, 18+l2, greave)
	c.P(9, 17+l2, greaveHL)
	c.P(9, 19+l2, col(pRust))
	c.P(10, 19+l2, col(pRust))
	c.P(11, 19+l2, col(pRust))

	// ── HP BAR ────────────────────────────────────────────────────────────────
	if e.hp > 0 && e.hp < e.maxHp {
		bw := int32(44)
		hbx := bx + int32(10*S) - bw/2
		hby := by - 14
		rl.DrawRectangle(hbx, hby, bw, 6, rgba(25, 8, 8, 210))
		fill := int32(float32(bw) * float32(e.hp) / float32(e.maxHp))
		rl.DrawRectangle(hbx, hby, fill, 6, col(pBlood))
		rl.DrawRectangleLines(hbx, hby, bw, 6, col(pGoldDk))
	}
}

// ─────────────────────────────────────────────────────────────────────────────
//  HUD
// ─────────────────────────────────────────────────────────────────────────────

func drawHUD() {
	p := &player

	// Background panel
	rl.DrawRectangle(12, 12, 220, 72, rgba(8, 4, 20, 200))
	rl.DrawRectangleLines(12, 12, 220, 72, rgba(mcGoldDk.R, mcGoldDk.G, mcGoldDk.B, 180))

	// HP orbs (hearts style)
	for i := 0; i < p.maxHp; i++ {
		ox := int32(20 + i*22)
		oy := int32(20)
		if i < p.hp {
			rl.DrawCircle(ox, oy, 8, rgba(pHPUI.R, pHPUI.G, pHPUI.B, 230))
			rl.DrawCircle(ox-2, oy-2, 3, rgba(255, 140, 140, 180))
		} else {
			rl.DrawCircleLines(ox, oy, 8, rgba(pHPUI.R, pHPUI.G, pHPUI.B, 80))
		}
	}

	// Stamina bar
	rl.DrawRectangle(20, 38, 190, 10, rgba(10, 20, 40, 200))
	stFill := int32(float32(190) * p.stamina / 100)
	rl.DrawRectangle(20, 38, stFill, 10, rgba(pStamUI.R, pStamUI.G, pStamUI.B, 220))
	rl.DrawRectangleLines(20, 38, 190, 10, rgba(pStamUI.R, pStamUI.G, pStamUI.B, 120))
	rl.DrawText("STAMINA", 22, 40, 8, rgba(pStamUI.R, pStamUI.G, pStamUI.B, 180))

	// Dodge cooldown indicator
	if p.dodgeCD > 0 {
		dcRatio := float32(p.dodgeCD) / DODGE_CD
		rl.DrawRectangle(20, 54, int32(float32(190)*dcRatio), 6, rgba(80, 80, 180, 150))
		rl.DrawText("DODGE CD", 22, 55, 7, rgba(150, 150, 255, 150))
	} else {
		rl.DrawText("DODGE READY", 22, 55, 7, rgba(100, 200, 255, 200))
	}

	// Score
	rl.DrawRectangle(SW-175, 12, 162, 32, rgba(8, 4, 20, 200))
	rl.DrawRectangleLines(SW-175, 12, 162, 32, rgba(mcGoldDk.R, mcGoldDk.G, mcGoldDk.B, 180))
	rl.DrawText(fmt.Sprintf("SCORE  %06d", score), SW-168, 20, 14, rgba(mcGoldHL.R, mcGoldHL.G, mcGoldHL.B, 230))

	// State text
	stateStr := [...]string{"IDLE", "RUN", "JUMP", "FALL", "ATTACK", "PARRY", "DODGE", "HURT", "DEAD"}
	if int(p.state) < len(stateStr) {
		rl.DrawText(stateStr[p.state], 20, SH-20, 11, rgba(mcGoldMd.R, mcGoldMd.G, mcGoldMd.B, 170))
	}

	// Action feedback
	if p.state == PARRYING {
		ratio := float32(p.parryTimer) / PARRY_DUR
		a := uint8(ratio * 255)
		if p.parryTimer > PARRY_DUR-PARRY_WIN {
			rl.DrawText("✦ PARRY ✦", SW/2-50, SH/2-80, 24, rgba(mcGoldHL.R, mcGoldHL.G, mcGoldHL.B, a))
		}
	}
	if p.state == DODGING {
		rl.DrawText("◈ ESQUIVE ◈", SW/2-55, SH/2-80, 22, rgba(mcStamUI.R, mcStamUI.G, mcStamUI.B, 230))
	}

	// Controls
	rl.DrawText("Q/D Déplacer  ESPACE Sauter  Clic Gauche Attaquer  Clic Droit Parer  2x Clic Droit Esquiver", 12, SH-14, 9, rgba(180, 165, 130, 140))

	// Death screen
	if p.state == DEAD {
		rl.DrawRectangle(0, 0, SW, SH, rgba(0, 0, 0, 155))
		rl.DrawText("✦  JOUEUR EST TOMBÉ  ✦", SW/2-175, SH/2-30, 32, rgba(mcCrim.R, mcCrim.G, mcCrim.B, 240))
		rl.DrawText("Appuyer sur  R  pour renaître", SW/2-145, SH/2+25, 20, rgba(mcMarb.R, mcMarb.G, mcMarb.B, 200))
	}
}

// ─────────────────────────────────────────────────────────────────────────────
//  MAIN
// ─────────────────────────────────────────────────────────────────────────────

func main() {
	rl.InitWindow(SW, SH, "JOUEUR — Épée d'Amphoreus")
	rl.SetTargetFPS(60)

	initGame()

	for !rl.WindowShouldClose() {
		gameTime++

		if player.state != DEAD {
			updatePlayer()
			updateEnemies()
		}
		updateParticles()

		if rl.IsKeyPressed(rl.KeyR) {
			initGame()
		}

		rl.BeginDrawing()
		rl.ClearBackground(mcSkyDeep)

		rl.BeginMode2D(camera)
		drawBackground()
		drawPlatforms()
		for i := range enemies {
			drawEnemy(&enemies[i])
		}
		drawPlayer()
		drawParticles()
		rl.EndMode2D()

		drawHUD()
		rl.EndDrawing()
	}

	rl.CloseWindow()
}
