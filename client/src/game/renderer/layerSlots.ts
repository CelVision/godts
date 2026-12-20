import { Container, Graphics, Sprite, TilingSprite } from 'pixi.js';

export interface RenderLayerSlots {
  worldLayer: Container;
  gridGfx: Graphics;
  sceneryLayer: Container;
  sceneryGfx: Graphics;
  obstacleGfx: Graphics;
  propLayer: Container;
  propGroundGfx: Graphics;
  propSpriteLayer: Container;
  propLabelLayer: Container;
  corpseLayer: Container;
  corpseGroundGfx: Graphics;
  corpseSpriteLayer: Container;
  corpseLabelLayer: Container;
  mineGfx: Graphics;
  telegraphLayer: Container;
  telegraphGfx: Graphics;
  mobilityGfx: Graphics;
  actorLayer: Container;
  actorGroundGfx: Graphics;
  actorPortraitLayer: Container;
  actorHudGfx: Graphics;
  actorLabelLayer: Container;
  bushLayer: Container;
  swingLayer: Container;
  vfxGfx: Graphics;
  fxLayer: Container;
  floatLayer: Container;
  floatBitmapLayer: Container;
  floatTagLayer: Container;
  speechLayer: Container;
  smokeGfx: Graphics;
  weatherRoot: Container;
  screenFxLayer: Container;
  itemSenseLayer: Container;
  itemGroundGfx: Graphics;
  itemSpriteLayer: Container;
  itemLabelLayer: Container;
  ringGfx: Graphics;
  reticleGfx: Graphics;
  reticleLayer: Container;
}

export interface ExternalWorldLayers {
  groundTiling?: TilingSprite | null;
  sceneryLayer: Container;
  sceneryGfx: Graphics;
  obstacleGfx: Graphics;
  propLayer: Container;
  bushLayer: Container;
  fogSprite: Sprite | null;
  fogGfx: Graphics;
  wallCapGfx: Graphics;
  weatherRoot: Container;
}

/**
 * Create the authoritative 26-layer + Split-Layer child slot hierarchy.
 * Preserves the exact z-order contract:
 *   ground -> grid -> scenery -> obstacles/props -> corpses -> mines ->
 *   telegraphs -> mobility -> actors -> bushes -> swings -> vfx -> fx ->
 *   floats -> speech -> smoke -> fog -> wallCap -> weather -> screenFx ->
 *   itemSense -> debugRings -> reticle
 */
export function createRenderLayerSlots(worldLayer: Container, ext: ExternalWorldLayers): RenderLayerSlots {
  const slots: RenderLayerSlots = {
    worldLayer,
    gridGfx: new Graphics(),
    sceneryLayer: ext.sceneryLayer,
    sceneryGfx: ext.sceneryGfx,
    obstacleGfx: ext.obstacleGfx,
    propLayer: ext.propLayer,
    propGroundGfx: new Graphics(),
    propSpriteLayer: new Container(),
    propLabelLayer: new Container(),
    corpseLayer: new Container(),
    corpseGroundGfx: new Graphics(),
    corpseSpriteLayer: new Container(),
    corpseLabelLayer: new Container(),
    mineGfx: new Graphics(),
    telegraphLayer: new Container(),
    telegraphGfx: new Graphics(),
    mobilityGfx: new Graphics(),
    actorLayer: new Container(),
    actorGroundGfx: new Graphics(),
    actorPortraitLayer: new Container(),
    actorHudGfx: new Graphics(),
    actorLabelLayer: new Container(),
    bushLayer: ext.bushLayer,
    swingLayer: new Container(),
    vfxGfx: new Graphics(),
    fxLayer: new Container(),
    floatLayer: new Container(),
    floatBitmapLayer: new Container(),
    floatTagLayer: new Container(),
    speechLayer: new Container(),
    smokeGfx: new Graphics(),
    weatherRoot: ext.weatherRoot,
    screenFxLayer: new Container(),
    itemSenseLayer: new Container(),
    itemGroundGfx: new Graphics(),
    itemSpriteLayer: new Container(),
    itemLabelLayer: new Container(),
    ringGfx: new Graphics(),
    reticleGfx: new Graphics(),
    reticleLayer: new Container(),
  };

  slots.gridGfx.label = 'layer:grid';
  slots.propGroundGfx.label = 'layer:propGround';
  slots.propSpriteLayer.label = 'layer:propSprite';
  slots.propLabelLayer.label = 'layer:propLabel';
  slots.corpseLayer.label = 'layer:corpseLegacy';
  slots.corpseGroundGfx.label = 'layer:corpseGround';
  slots.corpseSpriteLayer.label = 'layer:corpseSprite';
  slots.corpseLabelLayer.label = 'layer:corpseLabel';
  slots.mineGfx.label = 'layer:mine';
  slots.telegraphLayer.label = 'layer:telegraphSprite';
  slots.telegraphGfx.label = 'layer:telegraphGfx';
  slots.mobilityGfx.label = 'layer:mobility';
  slots.actorLayer.label = 'layer:actorLegacy';
  slots.actorGroundGfx.label = 'layer:actorGround';
  slots.actorPortraitLayer.label = 'layer:actorPortrait';
  slots.actorHudGfx.label = 'layer:actorHud';
  slots.actorLabelLayer.label = 'layer:actorLabel';
  slots.swingLayer.label = 'layer:swing';
  slots.vfxGfx.label = 'layer:vfxGfx';
  slots.fxLayer.label = 'layer:fx';
  slots.floatLayer.label = 'layer:floatLegacy';
  slots.floatBitmapLayer.label = 'layer:floatBitmap';
  slots.floatTagLayer.label = 'layer:floatTag';
  slots.speechLayer.label = 'layer:speech';
  slots.smokeGfx.label = 'layer:smoke';
  slots.screenFxLayer.label = 'layer:screenFx';
  slots.itemSenseLayer.label = 'layer:itemLegacy';
  slots.itemGroundGfx.label = 'layer:itemGround';
  slots.itemSpriteLayer.label = 'layer:itemSprite';
  slots.itemLabelLayer.label = 'layer:itemLabel';
  slots.ringGfx.label = 'layer:debugRing';
  slots.reticleGfx.label = 'layer:reticleGfx';
  slots.reticleLayer.label = 'layer:reticleSprite';

  const ordered: Array<Container | null> = [
    slots.gridGfx,
    slots.sceneryLayer,
    slots.sceneryGfx,
    slots.obstacleGfx,
    slots.propLayer,
    slots.propGroundGfx,
    slots.propSpriteLayer,
    slots.propLabelLayer,
    slots.corpseLayer,
    slots.corpseGroundGfx,
    slots.corpseSpriteLayer,
    slots.corpseLabelLayer,
    slots.mineGfx,
    slots.telegraphLayer,
    slots.telegraphGfx,
    slots.mobilityGfx,
    slots.actorLayer,
    slots.actorGroundGfx,
    slots.actorPortraitLayer,
    slots.actorHudGfx,
    slots.actorLabelLayer,
    slots.bushLayer,
    slots.swingLayer,
    slots.vfxGfx,
    slots.fxLayer,
    slots.floatLayer,
    slots.floatBitmapLayer,
    slots.floatTagLayer,
    slots.speechLayer,
    slots.smokeGfx,
    ext.fogSprite,
    ext.fogGfx,
    ext.wallCapGfx,
    slots.weatherRoot,
    slots.screenFxLayer,
    slots.itemSenseLayer,
    slots.itemGroundGfx,
    slots.itemSpriteLayer,
    slots.itemLabelLayer,
    slots.ringGfx,
    slots.reticleGfx,
    slots.reticleLayer,
  ];

  for (const child of ordered) {
    if (child) {
      worldLayer.addChild(child);
    }
  }

  return slots;
}
