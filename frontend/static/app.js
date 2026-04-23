function modeIs(...modes) {
  return (step) => modes.includes(step.params.mode);
}

function flagOn(fieldName) {
  return (step) => Boolean(step.params[fieldName]);
}

function flagOff(fieldName) {
  return (step) => !step.params[fieldName];
}

function all(...predicates) {
  return (step) => predicates.every((predicate) => predicate(step));
}

const LOCALE_STORAGE_KEY = "atelier-locale";

const STATIC_I18N = {
  "page.title": { zh: "在线图片处理工作台", en: "Online Image Processing Workbench" },
  "page.heading": { zh: "在线图片处理工作台", en: "Online Image Processing Workbench" },
  "source.title": { zh: "原图", en: "Source Image" },
  "source.meta.label": { zh: "源图信息", en: "Source Info" },
  "preview.title": { zh: "实时预览", en: "Live Preview" },
  "preview.meta.label": { zh: "输出信息", en: "Output Info" },
  "export.title": { zh: "导出策略", en: "Export Strategy" },
  "toggle.autoPreview": { zh: "自动预览", en: "Auto preview" },
  "toggle.autoRotate": { zh: "自动纠正方向", en: "Auto-correct orientation" },
  "toggle.stripMetadata": { zh: "剥离元数据", en: "Strip metadata" },
  "toggle.lossless": { zh: "无损输出", en: "Lossless output" },
  "toggle.palette": { zh: "PNG 调色板", en: "PNG palette" },
  "toggle.smartSubSample": { zh: "智能色度抽样", en: "Smart chroma subsampling" },
  "toggle.interlace": { zh: "渐进/交错扫描", en: "Progressive/interlaced scan" },
  "workflow.title": { zh: "多处理任务流", en: "Pipeline Builder" },
  "workflow.addStep": { zh: "添加步骤", en: "Add step" },
  "guide.source.title": { zh: "上传图片", en: "Upload an image" },
  "guide.source.body": { zh: "点击左侧画布选择源图，原图信息会显示在右侧。", en: "Click the source canvas to choose an image, then review its info on the right." },
  "guide.export.title": { zh: "目标导出图片格式", en: "Pick the output format" },
  "guide.export.body": { zh: "先确认输出格式，再按需调整质量、压缩和元数据策略。", en: "Choose the output format first, then fine-tune quality, compression, and metadata." },
  "guide.pipeline.title": { zh: "任务流添加", en: "Add pipeline steps" },
  "guide.pipeline.body": { zh: "按顺序加入处理节点，右侧预览会随着参数变化实时刷新。", en: "Add steps in sequence and the preview will refresh as parameters change." },
  "guide.delivery.title": { zh: "下载图片或导出代码", en: "Download or export code" },
  "guide.delivery.body": { zh: "确认预览满意后下载图片，或导出 JSON / Struct / Go 代码。", en: "Once the preview looks right, download the image or export JSON / Struct / Go code." },
  "dock.run": { zh: "运行流程", en: "Run pipeline" },
  "dock.reset": { zh: "重置", en: "Reset" },
  "dock.codeExport": { zh: "代码导出", en: "Code Export" },
  "dock.download": { zh: "下载图片", en: "Download Image" },
  "code.menuAria": { zh: "选择导出格式", en: "Choose export format" },
  "code.kind.json": { zh: "参数 JSON", en: "Parameter JSON" },
  "code.kind.struct": { zh: "处理 Struct", en: "Process Struct" },
  "code.kind.code": { zh: "处理代码", en: "Process Code" },
  "code.copy": { zh: "复制到剪贴板", en: "Copy to clipboard" },
  "common.close": { zh: "关闭", en: "Close" },
  "preview.zoom.title": { zh: "实时预览大图", en: "Preview Image" },
};

const TEXT_I18N = {
  "按尺寸、边长或比例缩放图片": { en: "Scale by dimension, edge, or ratio" },
  "模式": { en: "Mode" },
  "按宽度": { en: "By width" },
  "按高度": { en: "By height" },
  "按长边": { en: "By long edge" },
  "按短边": { en: "By short edge" },
  "按小比例边": { en: "By smaller ratio edge" },
  "按大比例边": { en: "By larger ratio edge" },
  "强制缩放": { en: "Force resize" },
  "按比例缩放": { en: "By scale ratio" },
  "比较尺寸": { en: "Reference size" },
  "宽度": { en: "Width" },
  "高度": { en: "Height" },
  "缩放比例": { en: "Scale ratio" },
  "允许向上拉伸": { en: "Allow upscale" },
  "按位置、居中或智能方式裁剪": { en: "Crop by position, center, or smart crop" },
  "居中裁剪": { en: "Center crop" },
  "智能裁剪": { en: "Smart crop" },
  "按目标比例裁切、补背景或模糊铺底": { en: "Adjust aspect ratio with crop, fill, or blur backdrop" },
  "纯色背景": { en: "Solid background" },
  "模糊背景": { en: "Blur background" },
  "背景色": { en: "Background color" },
  "宽比": { en: "Width ratio" },
  "高比": { en: "Height ratio" },
  "模糊半径": { en: "Blur radius" },
  "左偏移%": { en: "Left offset %" },
  "上偏移%": { en: "Top offset %" },
  "背景水平居中": { en: "Center background horizontally" },
  "背景垂直居中": { en: "Center background vertically" },
  "近似模糊": { en: "Approximate blur" },
  "按指定角度旋转图片": { en: "Rotate by a chosen angle" },
  "旋转角度": { en: "Rotation angle" },
  "添加高斯模糊效果": { en: "Apply Gaussian blur" },
  "制作圆角矩形或内切圆形": { en: "Create rounded rectangles or inscribed circles" },
  "圆角矩形": { en: "Rounded rectangle" },
  "内切圆": { en: "Inscribed circle" },
  "半径": { en: "Radius" },
  "调整亮度与对比度": { en: "Adjust brightness and contrast" },
  "亮度": { en: "Brightness" },
  "对比度": { en: "Contrast" },
  "加文字、平铺、旋转和相对定位": { en: "Add text, tiling, rotation, and relative placement" },
  "文字内容": { en: "Text" },
  "字体": { en: "Font" },
  "文字颜色": { en: "Text color" },
  "字号": { en: "Font size" },
  "透明度": { en: "Opacity" },
  "文本对齐": { en: "Text alignment" },
  "左对齐": { en: "Left" },
  "居中": { en: "Centered" },
  "右对齐": { en: "Right" },
  "横向间距": { en: "Horizontal gap" },
  "纵向间距": { en: "Vertical gap" },
  "X 数量": { en: "X count" },
  "Y 数量": { en: "Y count" },
  "文字 X 比例": { en: "Text X ratio" },
  "水平居中": { en: "Center horizontally" },
  "垂直居中": { en: "Center vertically" },
  "相对坐标": { en: "Relative position" },
  "平铺复制": { en: "Tile duplicate" },
  "叠加图片 Logo，可用本地文件或远程 URL": { en: "Overlay an image logo from a local file or remote URL" },
  "水印图": { en: "Watermark image" },
  "X 比例": { en: "X ratio" },
  "Y 比例": { en: "Y ratio" },
  "图片 + 文本的混合水印组合": { en: "Mixed watermark with image and text" },
  "混合水印图": { en: "Hybrid image" },
  "图文间距": { en: "Gap" },
  "组合对齐": { en: "Layout align" },
  "组合模式": { en: "Layout mode" },
  "文字左图片右": { en: "Text left, image right" },
  "文字右图片左": { en: "Text right, image left" },
  "文字上图片下": { en: "Text top, image bottom" },
  "文字下图片上": { en: "Text bottom, image top" },
  "文字嵌入图片": { en: "Text inside image" },
  "输出格式": { en: "Output format" },
  "保持原格式": { en: "Keep source format" },
  "质量": { en: "Quality" },
  "编码速度": { en: "Encoding speed" },
  "最大文件大小（字节）": { en: "Max file size (bytes)" },
  "等待上传": { en: "Awaiting upload" },
  "等待图片上传": { en: "Waiting for image upload" },
  "请先上传图片": { en: "Upload an image to begin" },
  "正在读取原图预览…": { en: "Reading source preview…" },
  "未知类型": { en: "Unknown type" },
  "源图已就绪，可以开始编排步骤。": { en: "Source image is ready. Start building your pipeline." },
  "文件": { en: "File" },
  "大小": { en: "Size" },
  "类型": { en: "Type" },
  "尺寸": { en: "Dimensions" },
  "预览": { en: "Preview" },
  "兼容": { en: "Compatible" },
  "不兼容": { en: "Unsupported" },
  "选择步骤类型": { en: "Select a step type" },
  "步骤类型": { en: "Step type" },
  "或使用远程 URL": { en: "Or use a remote URL" },
  "尚未生成": { en: "Not generated yet" },
  "待生成": { en: "Pending" },
  "正在刷新预览…": { en: "Refreshing preview…" },
  "格式": { en: "Format" },
  "预览已更新": { en: "Preview updated" },
  "未命名": { en: "Untitled" },
  "未指定资产": { en: "No asset selected" },
  "展开参数": { en: "Expand parameters" },
  "收起参数": { en: "Collapse parameters" },
  "点击查看实时预览大图": { en: "Click to open the full preview" },
  "当前格式不兼容，无法直接预览": { en: "This format cannot be previewed directly" },
  "当前输出格式不兼容，无法在页面内预览": { en: "The output format cannot be previewed in-page" },
  "当前浏览器无法直接预览这张原图，但仍可继续尝试处理。": { en: "This browser cannot preview the source image directly, but processing can still continue." },
  "请先上传一张源图。": { en: "Please upload a source image first." },
  "自动预览正在刷新…": { en: "Auto preview is refreshing…" },
  "正在渲染预览…": { en: "Rendering preview…" },
  "预览已更新，可以继续调参或直接下载。": { en: "Preview updated. Keep tuning or download it now." },
  "处理失败，请检查参数。": { en: "Processing failed. Check the parameters and try again." },
  "工作台已重置，等待新的图片和任务流。": { en: "Workbench reset. Ready for a new image and pipeline." },
  "拖入的文件不是图片，请重新选择。": { en: "The dropped file is not an image. Please choose another file." },
  "自动预览已开启，改动会自动刷新。": { en: "Auto preview is on. Changes will refresh automatically." },
  "自动预览已关闭，请手动点击渲染预览。": { en: "Auto preview is off. Click run to refresh manually." },
  "导出内容已复制到剪贴板。": { en: "Export content copied to clipboard." },
  "复制失败，请手动选择内容复制。": { en: "Copy failed. Please select the content manually." },
  "自动": { en: "Auto" },
  "手动": { en: "Manual" },
  "参数 JSON": { en: "Parameter JSON" },
  "处理 Struct": { en: "Process Struct" },
  "处理代码": { en: "Process Code" },
  "关闭大图预览": { en: "Close enlarged preview" },
  "关闭代码预览": { en: "Close code preview" },
  "关闭": { en: "Close" },
  "工作台已就绪": { en: "Workbench ready" },
  "上传图片并开始编排任务流。": { en: "Upload an image and start composing your pipeline." },
  "原图预览": { en: "Source preview" },
  "处理结果预览": { en: "Processed preview" },
  "实时预览大图": { en: "Preview image" },
};

function readStoredLocale() {
  try {
    const locale = window.localStorage.getItem(LOCALE_STORAGE_KEY);
    return locale === "en" ? "en" : "zh";
  } catch {
    return "zh";
  }
}

function storeLocale(locale) {
  try {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, locale);
  } catch {
    // Ignore storage failures.
  }
}

function activeLocale() {
  return state?.locale === "en" ? "en" : "zh";
}

function t(key) {
  const locale = activeLocale();
  return STATIC_I18N[key]?.[locale] || STATIC_I18N[key]?.zh || key;
}

function phrase(value) {
  const locale = activeLocale();
  return TEXT_I18N[value]?.[locale] || value;
}

const STEP_DEFS = [
  {
    type: "resize",
    label: "Resize",
    description: "按尺寸、边长或比例缩放图片",
    icon: "resize",
    group: "基础处理",
    accent: "#4f8cff",
    defaults: {
      mode: "width",
      width: 1200,
      height: 800,
      compareSize: 1080,
      stretch: false,
      scaleRatio: 0.8,
    },
    fields: [
      { name: "mode", label: "模式", kind: "select", span: 6, options: [
        ["width", "按宽度"],
        ["height", "按高度"],
        ["long-side", "按长边"],
        ["short-side", "按短边"],
        ["small-scale-side", "按小比例边"],
        ["big-scale-side", "按大比例边"],
        ["force", "强制缩放"],
        ["scale-ratio", "按比例缩放"],
      ]},
      { name: "compareSize", label: "比较尺寸", kind: "number", span: 6, min: 0, step: 1, visibleWhen: modeIs("long-side", "short-side") },
      { name: "width", label: "宽度", kind: "number", span: 4, min: 0, step: 1, visibleWhen: modeIs("width", "small-scale-side", "big-scale-side", "force") },
      { name: "height", label: "高度", kind: "number", span: 4, min: 0, step: 1, visibleWhen: modeIs("height", "small-scale-side", "big-scale-side", "force") },
      { name: "scaleRatio", label: "缩放比例", kind: "number", span: 4, min: 0, step: 0.1, visibleWhen: modeIs("scale-ratio") },
      { name: "stretch", label: "允许向上拉伸", kind: "checkbox", span: 12 },
    ],
    summary: (params) => {
      const label = modeLabel("resize", params.mode);
      if (params.mode === "width") return `${label} · ${params.width || "-"}px`;
      if (params.mode === "height") return `${label} · ${params.height || "-"}px`;
      if (params.mode === "long-side" || params.mode === "short-side") return `${label} · ${params.compareSize || "-"}px`;
      if (params.mode === "scale-ratio") return `${label} · ${params.scaleRatio || 0}`;
      return `${label} · ${params.width || "-"} × ${params.height || "-"}`;
    },
  },
  {
    type: "crop",
    label: "Crop",
    description: "按位置、居中或智能方式裁剪",
    icon: "crop",
    group: "基础处理",
    accent: "#ff8a4c",
    defaults: {
      width: 800,
      height: 800,
      positionX: 0,
      positionY: 0,
      center: true,
      smartCrop: false,
    },
    fields: [
      { name: "width", label: "宽度", kind: "number", span: 3, min: 1, step: 1 },
      { name: "height", label: "高度", kind: "number", span: 3, min: 1, step: 1 },
      { name: "positionX", label: "X", kind: "number", span: 3, step: 1, visibleWhen: flagOff("center") },
      { name: "positionY", label: "Y", kind: "number", span: 3, step: 1, visibleWhen: flagOff("center") },
      { name: "center", label: "居中裁剪", kind: "checkbox", span: 6 },
      { name: "smartCrop", label: "智能裁剪", kind: "checkbox", span: 6 },
    ],
    summary: (params) => `${params.width} × ${params.height}${params.center ? ` · ${phrase("居中")}` : ""}${params.smartCrop ? ` · ${phrase("智能裁剪")}` : ""}`,
  },
  {
    type: "aspect_ratio",
    label: "Aspect Ratio",
    description: "按目标比例裁切、补背景或模糊铺底",
    icon: "ratio",
    group: "基础处理",
    accent: "#7c8cff",
    defaults: {
      mode: "center-crop",
      widthRatio: 16,
      heightRatio: 9,
      backgroundColor: "#eaf2ff",
      blurSigma: 8,
      blurMarginLeft: 0,
      blurMarginTop: 0,
      blurHorizontalCenter: true,
      blurVerticalCenter: true,
      blurApproximate: true,
    },
    fields: [
      { name: "mode", label: "模式", kind: "select", span: 6, options: [
        ["center-crop", "居中裁剪"],
        ["add-background", "纯色背景"],
        ["blur-background", "模糊背景"],
        ["smart-crop", "智能裁剪"],
      ]},
      { name: "backgroundColor", label: "背景色", kind: "color", span: 6, visibleWhen: modeIs("add-background") },
      { name: "widthRatio", label: "宽比", kind: "number", span: 3, min: 1, step: 1 },
      { name: "heightRatio", label: "高比", kind: "number", span: 3, min: 1, step: 1 },
      { name: "blurSigma", label: "模糊半径", kind: "number", span: 3, min: 0, step: 1, visibleWhen: modeIs("blur-background") },
      { name: "blurMarginLeft", label: "左偏移%", kind: "number", span: 3, min: -100, max: 100, step: 1, visibleWhen: all(modeIs("blur-background"), flagOff("blurHorizontalCenter")) },
      { name: "blurMarginTop", label: "上偏移%", kind: "number", span: 4, min: -100, max: 100, step: 1, visibleWhen: all(modeIs("blur-background"), flagOff("blurVerticalCenter")) },
      { name: "blurHorizontalCenter", label: "背景水平居中", kind: "checkbox", span: 4, visibleWhen: modeIs("blur-background") },
      { name: "blurVerticalCenter", label: "背景垂直居中", kind: "checkbox", span: 4, visibleWhen: modeIs("blur-background") },
      { name: "blurApproximate", label: "近似模糊", kind: "checkbox", span: 12, visibleWhen: modeIs("blur-background") },
    ],
    summary: (params) => `${modeLabel("aspect_ratio", params.mode)} · ${params.widthRatio}:${params.heightRatio}`,
  },
  {
    type: "rotate",
    label: "Rotate",
    description: "按指定角度旋转图片",
    icon: "rotate",
    group: "基础处理",
    accent: "#5b8cff",
    defaults: { angle: 90 },
    fields: [{ name: "angle", label: "旋转角度", kind: "number", span: 12, min: 0, max: 360, step: 1 }],
    summary: (params) => `${params.angle}°`,
  },
  {
    type: "blur",
    label: "Blur",
    description: "添加高斯模糊效果",
    icon: "blur",
    group: "视觉增强",
    accent: "#9b6bff",
    defaults: { sigma: 4, approximate: true },
    fields: [
      { name: "sigma", label: "Sigma", kind: "number", span: 6, min: 1, step: 1 },
      { name: "approximate", label: "近似模糊", kind: "checkbox", span: 6 },
    ],
    summary: (params) => `Sigma ${params.sigma}${params.approximate ? ` · ${phrase("近似模糊")}` : ""}`,
  },
  {
    type: "round",
    label: "Round",
    description: "制作圆角矩形或内切圆形",
    icon: "round",
    group: "视觉增强",
    accent: "#9fb6d4",
    defaults: { mode: "rounded-rect", circle: 48 },
    fields: [
      { name: "mode", label: "模式", kind: "select", span: 6, options: [
        ["rounded-rect", "圆角矩形"],
        ["in-circle", "内切圆"],
      ]},
      { name: "circle", label: "半径", kind: "number", span: 6, min: 0, step: 1 },
    ],
    summary: (params) => `${modeLabel("round", params.mode)} · ${params.circle}px`,
  },
  {
    type: "color_space",
    label: "Color Space",
    description: "调整亮度与对比度",
    icon: "tune",
    group: "视觉增强",
    accent: "#ff5ea8",
    defaults: { brightness: 10, contrast: 1.1 },
    fields: [
      { name: "brightness", label: "亮度", kind: "number", span: 6, min: -250, max: 250, step: 1 },
      { name: "contrast", label: "对比度", kind: "number", span: 6, min: 0, max: 5, step: 0.1 },
    ],
    summary: (params) => `${phrase("亮度")} ${params.brightness} · ${phrase("对比度")} ${params.contrast}`,
  },
  {
    type: "text_watermark",
    label: "Text Watermark",
    description: "加文字、平铺、旋转和相对定位",
    icon: "text",
    group: "视觉增强",
    accent: "#36b8f0",
    defaults: {
      text: "image-process-ppl",
      color: "#2563eb",
      fontSize: 32,
      font: "sans 18",
      dissolve: 0.45,
      angle: -20,
      textAlign: "left",
      positionX: 8,
      positionY: 12,
      horizontalCenter: false,
      verticalCenter: false,
      relativePosition: false,
      replicate: true,
      horizontalMargin: 36,
      verticalMargin: 32,
      xCount: 4,
      yCount: 4,
      xTextRatio: 100,
    },
    fields: [
      { name: "text", label: "文字内容", kind: "textarea", span: 12, rows: 3 },
      { name: "font", label: "字体", kind: "text", span: 6 },
      { name: "color", label: "文字颜色", kind: "color", span: 6 },
      { name: "fontSize", label: "字号", kind: "number", span: 3, min: 1, step: 1 },
      { name: "dissolve", label: "透明度", kind: "number", span: 3, min: 0, max: 1, step: 0.05 },
      { name: "angle", label: "旋转角度", kind: "number", span: 3, min: -360, max: 360, step: 1 },
      { name: "textAlign", label: "文本对齐", kind: "select", span: 3, options: [
        ["left", "左对齐"],
        ["center", "居中"],
        ["right", "右对齐"],
      ]},
      { name: "positionX", label: "X", kind: "number", span: 3, step: 1, visibleWhen: flagOff("horizontalCenter") },
      { name: "positionY", label: "Y", kind: "number", span: 3, step: 1, visibleWhen: flagOff("verticalCenter") },
      { name: "horizontalMargin", label: "横向间距", kind: "number", span: 3, step: 1, visibleWhen: flagOn("replicate") },
      { name: "verticalMargin", label: "纵向间距", kind: "number", span: 3, step: 1, visibleWhen: flagOn("replicate") },
      { name: "xCount", label: "X 数量", kind: "number", span: 4, min: 0, step: 1, visibleWhen: flagOn("replicate") },
      { name: "yCount", label: "Y 数量", kind: "number", span: 4, min: 0, step: 1, visibleWhen: flagOn("replicate") },
      { name: "xTextRatio", label: "文字 X 比例", kind: "number", span: 4, min: 0, step: 1, visibleWhen: flagOn("replicate") },
      { name: "horizontalCenter", label: "水平居中", kind: "checkbox", span: 4 },
      { name: "verticalCenter", label: "垂直居中", kind: "checkbox", span: 4 },
      { name: "relativePosition", label: "相对坐标", kind: "checkbox", span: 4 },
      { name: "replicate", label: "平铺复制", kind: "checkbox", span: 12 },
    ],
    summary: (params) => `${truncate(params.text || "", 18)} · ${params.fontSize}px`,
  },
  {
    type: "image_watermark",
    label: "Image Watermark",
    description: "叠加图片 Logo，可用本地文件或远程 URL",
    icon: "stamp",
    group: "视觉增强",
    accent: "#ffb648",
    assetLabel: "水印图",
    defaults: {
      positionX: 24,
      positionY: 24,
      dissolve: 0.72,
      horizontalCenter: false,
      verticalCenter: false,
      relativePosition: false,
      xRatio: 100,
      yRatio: 100,
    },
    fields: [
      { name: "positionX", label: "X", kind: "number", span: 3, step: 1, visibleWhen: flagOff("horizontalCenter") },
      { name: "positionY", label: "Y", kind: "number", span: 3, step: 1, visibleWhen: flagOff("verticalCenter") },
      { name: "dissolve", label: "透明度", kind: "number", span: 3, min: 0, max: 1, step: 0.05 },
      { name: "xRatio", label: "X 比例", kind: "number", span: 3, min: 0, step: 1 },
      { name: "yRatio", label: "Y 比例", kind: "number", span: 4, min: 0, step: 1 },
      { name: "horizontalCenter", label: "水平居中", kind: "checkbox", span: 4 },
      { name: "verticalCenter", label: "垂直居中", kind: "checkbox", span: 4 },
      { name: "relativePosition", label: "相对坐标", kind: "checkbox", span: 12 },
    ],
    summary: (_, step) => `${step.assetFile?.name || step.assetUrl || phrase("未指定资产")}`,
  },
  {
    type: "hybrid_watermark",
    label: "Hybrid Watermark",
    description: "图片 + 文本的混合水印组合",
    icon: "blend",
    group: "视觉增强",
    accent: "#8f73ff",
    assetLabel: "混合水印图",
    defaults: {
      text: "PPL DEMO",
      color: "#0f172a",
      fontSize: 28,
      font: "sans 18",
      dissolve: 0.88,
      positionX: 50,
      positionY: 50,
      horizontalCenter: true,
      verticalCenter: true,
      relativePosition: true,
      gap: 12,
      xRatio: 100,
      textAlign: "left",
      hybridAlign: "left",
      mode: "text-left-image-right",
    },
    fields: [
      { name: "text", label: "文字内容", kind: "textarea", span: 12, rows: 2 },
      { name: "font", label: "字体", kind: "text", span: 6 },
      { name: "color", label: "文字颜色", kind: "color", span: 6 },
      { name: "fontSize", label: "字号", kind: "number", span: 3, min: 1, step: 1 },
      { name: "dissolve", label: "透明度", kind: "number", span: 3, min: 0, max: 1, step: 0.05 },
      { name: "gap", label: "图文间距", kind: "number", span: 3, min: 0, step: 1, visibleWhen: (step) => step.params.mode !== "text-in-image" },
      { name: "xRatio", label: "X 比例", kind: "number", span: 3, min: 0, step: 1 },
      { name: "positionX", label: "X", kind: "number", span: 3, step: 1, visibleWhen: flagOff("horizontalCenter") },
      { name: "positionY", label: "Y", kind: "number", span: 3, step: 1, visibleWhen: flagOff("verticalCenter") },
      { name: "textAlign", label: "文本对齐", kind: "select", span: 3, options: [
        ["left", "左对齐"],
        ["center", "居中"],
        ["right", "右对齐"],
      ]},
      { name: "hybridAlign", label: "组合对齐", kind: "select", span: 3, visibleWhen: (step) => step.params.mode !== "text-in-image", options: [
        ["left", "左对齐"],
        ["center", "居中"],
        ["right", "右对齐"],
      ]},
      { name: "mode", label: "组合模式", kind: "select", span: 6, options: [
        ["text-left-image-right", "文字左图片右"],
        ["text-right-image-left", "文字右图片左"],
        ["text-top-image-bottom", "文字上图片下"],
        ["text-bottom-image-top", "文字下图片上"],
        ["text-in-image", "文字嵌入图片"],
      ]},
      { name: "horizontalCenter", label: "水平居中", kind: "checkbox", span: 4 },
      { name: "verticalCenter", label: "垂直居中", kind: "checkbox", span: 4 },
      { name: "relativePosition", label: "相对坐标", kind: "checkbox", span: 4 },
    ],
    summary: (params, step) => `${truncate(params.text || "", 16)} · ${step.assetFile?.name || step.assetUrl || phrase("未指定资产")}`,
  },
];

const EXPORT_DEFAULTS = {
  format: "keep",
  quality: 80,
  speed: 4,
  maxSizeLimit: 0,
  backgroundColor: "#ffffff",
  autoRotate: true,
  stripMetadata: false,
  lossless: false,
  palette: false,
  smartSubSample: true,
  interlace: false,
};

function exportFormatIs(...formats) {
  return (ctx) => formats.includes(ctx.format);
}

const EXPORT_FIELDS = [
  { name: "format", label: "输出格式", kind: "select", options: [
    ["keep", "保持原格式"],
    ["jpeg", "JPEG"],
    ["png", "PNG"],
    ["webp", "WebP"],
    ["avif", "AVIF"],
    ["heif", "HEIF"],
    ["tiff", "TIFF"],
    ["gif", "GIF"],
    ["bmp", "BMP"],
  ], span: 12 },
  { name: "quality", label: "质量", kind: "number", min: 1, max: 100, step: 1, span: 6, visibleWhen: exportFormatIs("jpeg", "png", "webp", "heif", "avif") },
  { name: "speed", label: "编码速度", kind: "number", min: 0, max: 10, step: 1, span: 6, visibleWhen: exportFormatIs("png", "avif") },
  { name: "maxSizeLimit", label: "最大文件大小（字节）", kind: "number", min: 0, step: 1, span: 12, visibleWhen: (ctx) => (
    ctx.format === "jpeg" ||
    (ctx.format === "png" && ctx.export.palette) ||
    (["webp", "heif", "avif"].includes(ctx.format) && !ctx.export.lossless)
  ) },
  { name: "backgroundColor", label: "背景色", kind: "color", span: 12, visibleWhen: (ctx) => ctx.sourceFormat === "png" },
];

const EXPORT_TOGGLE_RULES = {
  autoRotate: { visibleWhen: () => true },
  stripMetadata: { visibleWhen: () => true },
  lossless: { visibleWhen: exportFormatIs("webp", "heif", "avif") },
  palette: { visibleWhen: exportFormatIs("png") },
  smartSubSample: { visibleWhen: exportFormatIs("webp") },
  interlace: { visibleWhen: exportFormatIs("jpeg", "png") },
};

const ICONS = {
  image: `<svg viewBox="0 0 24 24"><rect x="3" y="5" width="18" height="14" rx="2"></rect><circle cx="9" cy="10" r="1.5"></circle><path d="M21 15l-5-5L5 21"></path></svg>`,
  workflow: `<svg viewBox="0 0 24 24"><rect x="3" y="4" width="6" height="6" rx="2"></rect><rect x="15" y="4" width="6" height="6" rx="2"></rect><rect x="9" y="14" width="6" height="6" rx="2"></rect><path d="M9 7h6"></path><path d="M12 10v4"></path></svg>`,
  spark: `<svg viewBox="0 0 24 24"><path d="M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8z"></path></svg>`,
  layers: `<svg viewBox="0 0 24 24"><path d="M12 3l9 5-9 5-9-5 9-5z"></path><path d="M3 12l9 5 9-5"></path><path d="M3 16l9 5 9-5"></path></svg>`,
  chart: `<svg viewBox="0 0 24 24"><path d="M4 19h16"></path><path d="M7 16V9"></path><path d="M12 16V5"></path><path d="M17 16v-4"></path></svg>`,
  wand: `<svg viewBox="0 0 24 24"><path d="M3 21l9-9"></path><path d="M14 6l1-3 1 3 3 1-3 1-1 3-1-3-3-1 3-1z"></path><path d="M18 13l.8-2 .8 2 2 .8-2 .8-.8 2-.8-2-2-.8 2-.8z"></path></svg>`,
  eye: `<svg viewBox="0 0 24 24"><path d="M2 12s3.5-6 10-6 10 6 10 6-3.5 6-10 6-10-6-10-6z"></path><circle cx="12" cy="12" r="3"></circle></svg>`,
  deploy: `<svg viewBox="0 0 24 24"><path d="M12 3v12"></path><path d="M8 7l4-4 4 4"></path><rect x="4" y="15" width="16" height="6" rx="2"></rect></svg>`,
  upload: `<svg viewBox="0 0 24 24"><path d="M12 16V4"></path><path d="M7 9l5-5 5 5"></path><path d="M4 20h16"></path></svg>`,
  plus: `<svg viewBox="0 0 24 24"><path d="M12 5v14"></path><path d="M5 12h14"></path></svg>`,
  play: `<svg viewBox="0 0 24 24"><path d="M8 5l11 7-11 7z"></path></svg>`,
  download: `<svg viewBox="0 0 24 24"><path d="M12 4v12"></path><path d="M7 11l5 5 5-5"></path><path d="M4 20h16"></path></svg>`,
  info: `<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"></circle><path d="M12 10v5"></path><path d="M12 7h.01"></path></svg>`,
  reset: `<svg viewBox="0 0 24 24"><path d="M3 12a9 9 0 1 0 3-6.7"></path><path d="M3 4v5h5"></path></svg>`,
  resize: `<svg viewBox="0 0 24 24"><path d="M4 9V4h5"></path><path d="M20 15v5h-5"></path><path d="M20 9V4h-5"></path><path d="M4 15v5h5"></path></svg>`,
  crop: `<svg viewBox="0 0 24 24"><path d="M6 3v12a3 3 0 0 0 3 3h12"></path><path d="M18 21V9a3 3 0 0 0-3-3H3"></path></svg>`,
  ratio: `<svg viewBox="0 0 24 24"><rect x="3" y="5" width="18" height="14" rx="2"></rect><path d="M8 10h8"></path><path d="M8 14h4"></path></svg>`,
  rotate: `<svg viewBox="0 0 24 24"><path d="M3 12a9 9 0 1 0 3-6.7"></path><path d="M3 4v5h5"></path></svg>`,
  blur: `<svg viewBox="0 0 24 24"><path d="M5 9c1-2 3-3 5-3"></path><path d="M3 15c2 2 4 3 7 3"></path><path d="M14 6c3 0 5 2 6 5"></path><path d="M13 18c3 0 5-1 7-3"></path></svg>`,
  round: `<svg viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16" rx="5"></rect></svg>`,
  tune: `<svg viewBox="0 0 24 24"><path d="M4 21v-7"></path><path d="M4 10V3"></path><path d="M12 21v-9"></path><path d="M12 8V3"></path><path d="M20 21v-5"></path><path d="M20 12V3"></path><path d="M2 14h4"></path><path d="M10 8h4"></path><path d="M18 16h4"></path></svg>`,
  text: `<svg viewBox="0 0 24 24"><path d="M4 6h16"></path><path d="M12 6v12"></path><path d="M8 18h8"></path></svg>`,
  stamp: `<svg viewBox="0 0 24 24"><path d="M7 14h10l2 4H5l2-4z"></path><path d="M9 14V9a3 3 0 1 1 6 0v5"></path></svg>`,
  blend: `<svg viewBox="0 0 24 24"><circle cx="9" cy="12" r="5"></circle><circle cx="15" cy="12" r="5"></circle></svg>`,
  arrowUp: `<svg viewBox="0 0 24 24"><path d="M12 19V5"></path><path d="M6 11l6-6 6 6"></path></svg>`,
  arrowDown: `<svg viewBox="0 0 24 24"><path d="M12 5v14"></path><path d="M18 13l-6 6-6-6"></path></svg>`,
  arrowLeft: `<svg viewBox="0 0 24 24"><path d="M19 12H5"></path><path d="M12 19l-7-7 7-7"></path></svg>`,
  duplicate: `<svg viewBox="0 0 24 24"><rect x="9" y="9" width="10" height="10" rx="2"></rect><rect x="5" y="5" width="10" height="10" rx="2"></rect></svg>`,
  trash: `<svg viewBox="0 0 24 24"><path d="M4 7h16"></path><path d="M10 11v6"></path><path d="M14 11v6"></path><path d="M6 7l1 12h10l1-12"></path><path d="M9 7V4h6v3"></path></svg>`,
  close: `<svg viewBox="0 0 24 24"><path d="M6 6l12 12"></path><path d="M18 6l-12 12"></path></svg>`,
};

const state = {
  locale: readStoredLocale(),
  sourceFile: null,
  sourceObjectUrl: "",
  sourceDimensions: null,
  sourcePreviewCompatible: null,
  sourceDragDepth: 0,
  autoPreview: true,
  export: structuredClone(EXPORT_DEFAULTS),
  exportPreviewKind: "json",
  steps: [],
  logs: [],
  result: {
    url: "",
    format: "",
    width: "",
    height: "",
    size: 0,
    compatible: null,
  },
  previewTimer: null,
  requestToken: 0,
  activeController: null,
  lastSuccessfulFingerprint: "",
  exportPreviewEditor: null,
  statusMessage: "等待图片上传",
  statusTone: "info",
  onboarding: {
    exportFormatPicked: false,
  },
};

const elements = {
  form: document.querySelector("#process-form"),
  localeButtons: [...document.querySelectorAll("[data-locale-switch]")],
  sourceInput: document.querySelector("#image"),
  sourceUploadStage: document.querySelector(".atelier-upload") || document.querySelector(".upload-stage"),
  sourcePreviewFrame: document.querySelector(".source-frame"),
  sourcePreview: document.querySelector("#source-preview"),
  sourcePreviewState: document.querySelector("#source-preview-state"),
  sourceMeta: document.querySelector("#source-meta"),
  sourceFacts: document.querySelector("#source-facts"),
  sourceStatusPill: document.querySelector("#source-status-pill"),
  stepTypeSelect: document.querySelector("#step-type-select"),
  addStepButton: document.querySelector("#add-step-button"),
  quickAddGrid: document.querySelector("#quick-add-grid"),
  stepList: document.querySelector("#step-list"),
  flowSummary: document.querySelector("#flow-summary"),
  processButton: document.querySelector("#process-button"),
  resetButton: document.querySelector("#reset-button"),
  downloadLink: document.querySelector("#download-link"),
  resultPreviewFrame: document.querySelector(".result-frame"),
  resultPreview: document.querySelector("#result-preview"),
  resultPreviewState: document.querySelector("#result-preview-state"),
  resultMeta: document.querySelector("#result-meta"),
  resultFacts: document.querySelector("#result-facts"),
  resultStatusPill: document.querySelector("#result-status-pill"),
  statusText: document.querySelector("#status-text"),
  exportFields: document.querySelector("#export-fields"),
  codeExportTrigger: document.querySelector("#code-export-trigger"),
  codeExportMenu: document.querySelector("#code-export-menu"),
  exportModal: document.querySelector("#export-modal"),
  exportModalTitle: document.querySelector("#export-modal-title"),
  exportPreview: document.querySelector("#export-preview"),
  copyExportButton: document.querySelector("#copy-export-button"),
  closeExportModalButtons: [...document.querySelectorAll("[data-export-modal-close]")],
  previewModal: document.querySelector("#preview-modal"),
  previewModalImage: document.querySelector("#preview-modal-image"),
  previewModalMeta: document.querySelector("#preview-modal-meta"),
  closePreviewModalButtons: [...document.querySelectorAll("[data-preview-modal-close]")],
  exportPreviewButtons: [...document.querySelectorAll("[data-export-preview-kind]")],
  guideCards: [...document.querySelectorAll("[data-guide-card]")],
  activityLog: document.querySelector("#activity-log"),
  autoPreview: document.querySelector("#auto-preview"),
  exportToggleInputs: [...document.querySelectorAll(".toggle-stack [data-export-field]")],
  metricStepCount: document.querySelector("#metric-step-count"),
  metricPreviewMode: document.querySelector("#metric-preview-mode"),
  metricExportFormat: document.querySelector("#metric-export-format"),
};

function icon(name) {
  return ICONS[name] || ICONS.info;
}

function applyStaticIcons() {
  document.querySelectorAll("[data-icon]").forEach((node) => {
    node.innerHTML = icon(node.dataset.icon);
  });
}

function updateLocaleControls() {
  elements.localeButtons.forEach((button) => {
    const active = button.dataset.localeSwitch === state.locale;
    button.classList.toggle("is-active", active);
    button.setAttribute("aria-pressed", active ? "true" : "false");
  });
}

function applyDocumentI18n() {
  document.documentElement.lang = state.locale === "en" ? "en" : "zh-CN";
  document.title = t("page.title");

  document.querySelectorAll("[data-i18n]").forEach((node) => {
    node.textContent = t(node.dataset.i18n);
  });

  if (elements.sourceInput) {
    elements.sourceInput.setAttribute("aria-label", phrase("请先上传图片"));
  }
  if (elements.sourcePreview) {
    elements.sourcePreview.alt = phrase("原图预览");
  }
  if (elements.resultPreview) {
    elements.resultPreview.alt = phrase("处理结果预览");
  }
  if (elements.previewModalImage) {
    elements.previewModalImage.alt = phrase("实时预览大图");
  }
  if (elements.codeExportMenu) {
    elements.codeExportMenu.setAttribute("aria-label", t("code.menuAria"));
  }

  document.querySelectorAll("[data-export-modal-close]").forEach((node) => {
    node.setAttribute("aria-label", phrase("关闭代码预览"));
  });
  document.querySelectorAll("[data-preview-modal-close]").forEach((node) => {
    node.setAttribute("aria-label", phrase("关闭大图预览"));
  });

  updateLocaleControls();
}

function setLocale(locale) {
  const nextLocale = locale === "en" ? "en" : "zh";
  if (state.locale !== nextLocale) {
    state.locale = nextLocale;
    storeLocale(nextLocale);
  }
  closeCustomSelects();
  closeCodeExportMenu();
  applyDocumentI18n();
  renderStepSelect();
  renderQuickAdd();
  syncExportControls();
  renderAll();
  renderActivity();
  updateStatus(state.statusMessage, state.statusTone);
  applyStaticIcons();
}

function stepDef(type) {
  return STEP_DEFS.find((item) => item.type === type) || STEP_DEFS[0];
}

function setPreviewState(type, status, message) {
  const imageEl = type === "source" ? elements.sourcePreview : elements.resultPreview;
  const stateEl = type === "source" ? elements.sourcePreviewState : elements.resultPreviewState;
  if (!imageEl || !stateEl) return;
  imageEl.classList.toggle("is-hidden", status !== "ready");
  stateEl.textContent = phrase(message);
  stateEl.classList.toggle("is-hidden", status === "ready");
  stateEl.classList.toggle("is-error", status === "error");
  if (type === "result") {
    syncResultPreviewZoomState();
  }
}

function syncGuideCards() {
  if (!elements.guideCards.length) return;
  const visibility = {
    source: !state.sourceFile,
    export: !state.onboarding.exportFormatPicked,
    pipeline: state.steps.length === 0,
    delivery: !state.result.url,
  };
  elements.guideCards.forEach((card) => {
    card.classList.toggle("hidden", !visibility[card.dataset.guideCard]);
  });
}

function renderSourcePanelState() {
  if (!elements.sourceMeta || !elements.sourceStatusPill) return;
  if (!state.sourceFile) {
    elements.sourceMeta.textContent = phrase("等待上传");
    elements.sourceStatusPill.innerHTML = `${icon("upload")}<span>${phrase("等待上传")}</span>`;
    setPreviewState("source", "idle", "请先上传图片");
    return;
  }

  if (state.sourcePreviewCompatible === false) {
    setPreviewState("source", "error", "当前格式不兼容，无法直接预览");
    return;
  }

  if (state.sourcePreviewCompatible === true || state.sourceDimensions) {
    setPreviewState("source", "ready", "");
    return;
  }

  setPreviewState("source", "loading", "正在读取原图预览…");
}

function inferSourceFormat(file) {
  if (!file) return "";
  const fileType = (file.type || "").toLowerCase();
  if (fileType.includes("jpeg") || fileType.includes("jpg")) return "jpeg";
  if (fileType.includes("png")) return "png";
  if (fileType.includes("webp")) return "webp";
  if (fileType.includes("avif")) return "avif";
  if (fileType.includes("heic") || fileType.includes("heif")) return "heif";
  if (fileType.includes("tiff")) return "tiff";
  if (fileType.includes("gif")) return "gif";
  if (fileType.includes("bmp")) return "bmp";

  const lowerName = (file.name || "").toLowerCase();
  if (lowerName.endsWith(".jpg") || lowerName.endsWith(".jpeg")) return "jpeg";
  if (lowerName.endsWith(".png")) return "png";
  if (lowerName.endsWith(".webp")) return "webp";
  if (lowerName.endsWith(".avif")) return "avif";
  if (lowerName.endsWith(".heic") || lowerName.endsWith(".heif")) return "heif";
  if (lowerName.endsWith(".tif") || lowerName.endsWith(".tiff")) return "tiff";
  if (lowerName.endsWith(".gif")) return "gif";
  if (lowerName.endsWith(".bmp")) return "bmp";
  return "";
}

function effectiveExportFormat() {
  if (state.export.format && state.export.format !== "keep") return state.export.format;
  return inferSourceFormat(state.sourceFile);
}

function exportContext() {
  return {
    format: effectiveExportFormat(),
    export: state.export,
    sourceFormat: inferSourceFormat(state.sourceFile),
  };
}

function isExportFieldVisible(field) {
  if (!field.visibleWhen) return true;
  return Boolean(field.visibleWhen(exportContext()));
}

function isExportToggleVisible(name) {
  const rule = EXPORT_TOGGLE_RULES[name];
  if (!rule?.visibleWhen) return true;
  return Boolean(rule.visibleWhen(exportContext()));
}

function normalizeExportState() {
  EXPORT_FIELDS.forEach((field) => {
    if (isExportFieldVisible(field)) return;
    state.export[field.name] = structuredClone(EXPORT_DEFAULTS[field.name]);
  });

  Object.keys(EXPORT_TOGGLE_RULES).forEach((name) => {
    if (isExportToggleVisible(name)) return;
    state.export[name] = structuredClone(EXPORT_DEFAULTS[name]);
  });
}

function renderExportToggleVisibility() {
  Object.keys(EXPORT_TOGGLE_RULES).forEach((name) => {
    const chip = document.querySelector(`[data-export-toggle="${name}"]`);
    if (!chip) return;
    chip.classList.toggle("is-hidden", !isExportToggleVisible(name));
    const input = chip.querySelector("[data-export-field]");
    if (input) input.checked = Boolean(state.export[name]);
  });
}

function syncExportControls() {
  normalizeExportState();
  renderExportFields();
  renderExportToggleVisibility();
  renderMetrics();
  renderExportPreview();
  applyStaticIcons();
}

function closeCustomSelects(except = null) {
  document.querySelectorAll(".custom-select.is-open").forEach((select) => {
    if (select === except) return;
    select.classList.remove("is-open");
    const trigger = select.querySelector("[data-custom-select-trigger]");
    if (trigger) trigger.setAttribute("aria-expanded", "false");
  });
}

function renderCustomSelectControl(attrs, options, value) {
  const selected = options.find(([option]) => option === value) || options[0] || ["", ""];
  return `
    <span class="custom-select">
      <select class="custom-select-native" ${attrs.join(" ")}>
        ${options.map(([option, label]) => `<option value="${option}" ${option === selected[0] ? "selected" : ""}>${phrase(label)}</option>`).join("")}
      </select>
      <button type="button" class="custom-select-trigger" data-custom-select-trigger aria-haspopup="listbox" aria-expanded="false">
        <span class="custom-select-value">${escapeHtml(phrase(selected[1] || selected[0]))}</span>
        <span class="icon-slot">${icon("arrowDown")}</span>
      </button>
      <div class="custom-select-menu" role="listbox">
        ${options.map(([option, label]) => `<button type="button" class="custom-select-option ${option === selected[0] ? "is-active" : ""}" data-custom-select-option="${escapeHtml(option)}">${escapeHtml(phrase(label))}</button>`).join("")}
      </div>
    </span>
  `;
}

function exportKindLabel(kind = state.exportPreviewKind) {
  return t(`code.kind.${kind}`) || t("code.kind.json");
}

function closeCodeExportMenu() {
  if (!elements.codeExportMenu || !elements.codeExportTrigger) return;
  elements.codeExportMenu.classList.add("hidden");
  elements.codeExportTrigger.setAttribute("aria-expanded", "false");
}

function toggleCodeExportMenu(forceOpen) {
  if (!elements.codeExportMenu || !elements.codeExportTrigger) return;
  const nextOpen = typeof forceOpen === "boolean" ? forceOpen : elements.codeExportMenu.classList.contains("hidden");
  elements.codeExportMenu.classList.toggle("hidden", !nextOpen);
  elements.codeExportTrigger.setAttribute("aria-expanded", nextOpen ? "true" : "false");
}

function openExportModal(kind = state.exportPreviewKind) {
  if (kind) {
    state.exportPreviewKind = kind;
  }
  renderExportPreview();
  closeCodeExportMenu();
  if (!elements.exportModal) return;
  elements.exportModal.classList.remove("hidden");
  elements.exportModal.setAttribute("aria-hidden", "false");
  window.requestAnimationFrame(() => {
    state.exportPreviewEditor?.refresh();
  });
}

function closeExportModal() {
  if (!elements.exportModal) return;
  elements.exportModal.classList.add("hidden");
  elements.exportModal.setAttribute("aria-hidden", "true");
}

function isResultPreviewZoomable() {
  return Boolean(
    state.result.url &&
    elements.resultPreview &&
    !elements.resultPreview.classList.contains("is-hidden") &&
    state.result.compatible !== false
  );
}

function syncResultPreviewZoomState() {
  if (!elements.resultPreviewFrame) return;
  const zoomable = isResultPreviewZoomable();
  elements.resultPreviewFrame.classList.toggle("is-zoomable", zoomable);
  if (zoomable) {
    elements.resultPreviewFrame.setAttribute("tabindex", "0");
    elements.resultPreviewFrame.setAttribute("role", "button");
    elements.resultPreviewFrame.setAttribute("aria-label", phrase("点击查看实时预览大图"));
    return;
  }
  elements.resultPreviewFrame.setAttribute("tabindex", "-1");
  elements.resultPreviewFrame.removeAttribute("role");
  elements.resultPreviewFrame.removeAttribute("aria-label");
}

function refreshPreviewModalContent() {
  if (!elements.previewModalImage || !elements.previewModalMeta) return;
  if (!state.result.url) {
    elements.previewModalImage.removeAttribute("src");
    elements.previewModalMeta.textContent = phrase("尚未生成");
    return;
  }

  elements.previewModalImage.src = state.result.url;
  const dimensions = (
    state.result.width &&
    state.result.height &&
    state.result.width !== "-" &&
    state.result.height !== "-"
  ) ? `${state.result.width} × ${state.result.height}` : "";
  elements.previewModalMeta.textContent = [dimensions, state.result.format?.toUpperCase(), formatBytes(state.result.size)]
    .filter(Boolean)
    .join(" · ");
}

function openPreviewModal() {
  if (!isResultPreviewZoomable() || !elements.previewModal) return;
  refreshPreviewModalContent();
  elements.previewModal.classList.remove("hidden");
  elements.previewModal.setAttribute("aria-hidden", "false");
}

function closePreviewModal() {
  if (!elements.previewModal) return;
  elements.previewModal.classList.add("hidden");
  elements.previewModal.setAttribute("aria-hidden", "true");
}

function editorModeForExportKind(kind) {
  if (kind === "json") {
    return { name: "javascript", json: true };
  }
  return "go";
}

function ensureExportPreviewEditor() {
  if (!elements.exportPreview || state.exportPreviewEditor || !window.CodeMirror) return;
  state.exportPreviewEditor = window.CodeMirror(elements.exportPreview, {
    value: "",
    mode: editorModeForExportKind(state.exportPreviewKind),
    theme: "material-darker",
    readOnly: "nocursor",
    lineNumbers: true,
    lineWrapping: true,
    viewportMargin: Infinity,
  });
  elements.exportPreview.classList.add("is-editor-mounted");
}

function truncate(value, length) {
  if (!value) return phrase("未命名");
  return value.length > length ? `${value.slice(0, length)}…` : value;
}

function modeLabel(type, value) {
  const def = stepDef(type);
  const field = def.fields.find((item) => item.name === "mode");
  if (!field) return value;
  const hit = field.options.find(([option]) => option === value);
  return hit ? phrase(hit[1]) : value;
}

function createStep(type = STEP_DEFS[0].type) {
  const def = stepDef(type);
  return {
    id: `step-${Date.now()}-${Math.random().toString(16).slice(2, 8)}`,
    type,
    collapsed: false,
    params: structuredClone(def.defaults),
    assetFile: null,
    assetUrl: "",
  };
}

function pushLog(title, detail) {
  state.logs.unshift({
    id: `${Date.now()}-${Math.random().toString(16).slice(2, 7)}`,
    title,
    detail,
    at: new Date().toLocaleTimeString("zh-CN", { hour: "2-digit", minute: "2-digit", second: "2-digit" }),
  });
  state.logs = state.logs.slice(0, 8);
  renderActivity();
}

function formatBytes(bytes) {
  if (!Number.isFinite(bytes) || bytes <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB"];
  let value = bytes;
  let idx = 0;
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024;
    idx += 1;
  }
  return `${value.toFixed(value >= 10 || idx === 0 ? 0 : 1)} ${units[idx]}`;
}

function clearPreviewTimer() {
  if (!state.previewTimer) return;
  window.clearTimeout(state.previewTimer);
  state.previewTimer = null;
}

function cancelActiveRequest() {
  if (!state.activeController) return;
  state.activeController.abort();
  state.activeController = null;
}

function updateStatus(message, tone = "info") {
  if (!elements.statusText) return;
  const iconName = tone === "error" ? "info" : tone === "success" ? "spark" : "info";
  state.statusMessage = message;
  state.statusTone = tone;
  elements.statusText.innerHTML = `${icon(iconName)}<span>${phrase(message)}</span>`;
  elements.statusText.style.color = tone === "error" ? "var(--danger)" : tone === "success" ? "var(--success)" : "var(--ink-soft)";
}

function setUploadStageDragState(isActive) {
  if (!elements.sourceUploadStage) return;
  elements.sourceUploadStage.classList.toggle("is-drag-over", isActive);
}

function setSourceFile(file) {
  if (state.sourceObjectUrl) {
    URL.revokeObjectURL(state.sourceObjectUrl);
    state.sourceObjectUrl = "";
  }

  state.sourceFile = file || null;
  state.sourceDimensions = null;
  state.sourcePreviewCompatible = null;
  state.lastSuccessfulFingerprint = "";
  setUploadStageDragState(false);

  if (!file) {
    if (elements.sourcePreview) elements.sourcePreview.removeAttribute("src");
    if (elements.sourceMeta) elements.sourceMeta.textContent = phrase("等待上传");
    if (elements.sourceFacts) elements.sourceFacts.innerHTML = "";
    if (elements.sourceStatusPill) elements.sourceStatusPill.innerHTML = `${icon("upload")}<span>${phrase("等待上传")}</span>`;
    setPreviewState("source", "idle", "请先上传图片");
    return;
  }

  state.sourceObjectUrl = URL.createObjectURL(file);
  setPreviewState("source", "loading", "正在读取原图预览…");
  if (elements.sourcePreview) elements.sourcePreview.src = state.sourceObjectUrl;
  if (elements.sourceMeta) elements.sourceMeta.textContent = `${file.type || phrase("未知类型")} · ${formatBytes(file.size)}`;
  if (elements.sourceStatusPill) elements.sourceStatusPill.innerHTML = `${icon("image")}<span>${truncate(file.name, 24)}</span>`;
  renderSourceFacts();
}

function commitSourceFile(file, sourceLabel = "上传源图") {
  setSourceFile(file);
  syncExportControls();
  renderAll();
  if (!file) {
    updateStatus("等待图片上传");
    return;
  }

  updateStatus("源图已就绪，可以开始编排步骤。");
  pushLog(sourceLabel, `${truncate(file.name, 24)} · ${formatBytes(file.size)}`);
  maybeSchedulePreview();
}

function renderSourceFacts() {
  if (!elements.sourceFacts) return;
  if (!state.sourceFile) {
    elements.sourceFacts.innerHTML = "";
    return;
  }

  const facts = [
    `${phrase("文件")}: ${truncate(state.sourceFile.name, 20)}`,
    `${phrase("大小")}: ${formatBytes(state.sourceFile.size)}`,
    `${phrase("类型")}: ${state.sourceFile.type || phrase("未知类型")}`,
  ];
  if (state.sourceDimensions) {
    facts.push(`${phrase("尺寸")}: ${state.sourceDimensions.width}×${state.sourceDimensions.height}`);
  }
  if (state.sourcePreviewCompatible === true) {
    facts.push(`${phrase("预览")}: ${phrase("兼容")}`);
  }
  if (state.sourcePreviewCompatible === false) {
    facts.push(`${phrase("预览")}: ${phrase("不兼容")}`);
  }
  elements.sourceFacts.innerHTML = facts.map((item) => `<span class="fact-chip">${item}</span>`).join("");
}

function renderQuickAdd() {
  if (!elements.quickAddGrid) return;
  elements.quickAddGrid.innerHTML = STEP_DEFS.map((def) => `
    <button class="quick-add-button" type="button" data-add-type="${def.type}" title="${phrase(def.description)}">
      <span class="quick-add-icon icon-slot">${icon(def.icon)}</span>
      <span>${def.label}</span>
    </button>
  `).join("");
}

function renderStepSelect() {
  if (!elements.stepTypeSelect) return;
  const options = STEP_DEFS.map((def) => [def.type, `${def.label} · ${phrase(def.description)}`]);
  const currentValue = elements.stepTypeSelect.value || STEP_DEFS[0].type;
  const host = elements.stepTypeSelect.closest(".custom-select") || elements.stepTypeSelect.closest(".select-shell");
  if (host) {
    host.outerHTML = renderCustomSelectControl([`id="step-type-select"`, `aria-label="${phrase("选择步骤类型")}"`], options, currentValue);
    elements.stepTypeSelect = document.querySelector("#step-type-select");
    return;
  }
  elements.stepTypeSelect.innerHTML = options.map(([value, label]) => `<option value="${value}">${label}</option>`).join("");
}

function renderExportFields() {
  if (!elements.exportFields) return;
  const visibleFields = EXPORT_FIELDS.filter((field) => isExportFieldVisible(field));
  elements.exportFields.innerHTML = visibleFields.map((field) => `
    <label class="field ${field.span ? `span-${field.span}` : "span-12"}${field.name === "backgroundColor" ? " field-color-compact" : ""}">
      <span class="label">${phrase(field.label)}</span>
      ${renderFieldInput({
        owner: "export",
        field,
        value: state.export[field.name],
      })}
    </label>
  `).join("");
}

function renderFlowSummary() {
  if (!elements.flowSummary) return;
  if (!state.steps.length) {
    elements.flowSummary.innerHTML = "";
    return;
  }

  elements.flowSummary.innerHTML = state.steps.map((step, index) => {
    const def = stepDef(step.type);
    return `<span class="flow-chip">${icon(def.icon)}${index + 1}. ${def.label}</span>`;
  }).join("");
}

function isFieldVisible(step, field) {
  if (!field.visibleWhen) return true;
  return Boolean(field.visibleWhen(step, step.params));
}

function getVisibleFields(step, def = stepDef(step.type)) {
  return def.fields.filter((field) => isFieldVisible(step, field));
}

function normalizeStepParams(step) {
  const def = stepDef(step.type);
  const defaults = def.defaults || {};
  def.fields.forEach((field) => {
    if (isFieldVisible(step, field)) return;
    if (Object.prototype.hasOwnProperty.call(defaults, field.name)) {
      step.params[field.name] = structuredClone(defaults[field.name]);
    }
  });
}

function renderStepList() {
  if (!elements.stepList) return;
  if (!state.steps.length) {
    elements.stepList.innerHTML = "";
    syncGuideCards();
    return;
  }

  elements.stepList.innerHTML = state.steps.map((step, index) => renderStepCard(step, index)).join("");
  syncGuideCards();
}

function renderStepCard(step, index) {
  const def = stepDef(step.type);
  const visibleFields = getVisibleFields(step, def);
  const collapsed = Boolean(step.collapsed);
  return `
    <article class="step-card ${collapsed ? "is-collapsed" : ""}" data-step-id="${step.id}" style="--item-accent:${def.accent || "#4f8cff"};">
      <div class="step-card-header">
        <div class="step-head">
          <span class="step-number">${String(index + 1).padStart(2, "0")}</span>
          <div class="step-title">
            <strong>${def.label}</strong>
            <span>${def.summary(step.params, step)}</span>
          </div>
        </div>
        <div class="step-actions">
          <button type="button" class="step-toggle-button" data-step-action="toggle-collapse" data-step-id="${step.id}" title="${phrase(collapsed ? "展开参数" : "收起参数")}" aria-label="${phrase(collapsed ? "展开参数" : "收起参数")}">
            ${collapsed ? icon("arrowDown") : icon("arrowUp")}
          </button>
          <button type="button" data-step-action="duplicate" data-step-id="${step.id}">${icon("duplicate")}</button>
          <button type="button" data-step-action="up" data-step-id="${step.id}">${icon("arrowUp")}</button>
          <button type="button" data-step-action="down" data-step-id="${step.id}">${icon("arrowDown")}</button>
          <button type="button" data-step-action="delete" data-step-id="${step.id}">${icon("trash")}</button>
        </div>
      </div>

      <label class="field span-12">
        <span class="label">${phrase("步骤类型")}</span>
        ${renderCustomSelectControl([`data-step-type="${step.id}"`], STEP_DEFS.map((item) => [item.type, `${item.label} · ${phrase(item.description)}`]), step.type)}
      </label>

      ${collapsed ? "" : `
        ${renderAssetFields(step, def)}
        <div class="field-grid">
          ${visibleFields.map((field) => renderStepField(step, field)).join("")}
        </div>
      `}
    </article>
  `;
}

function renderAssetFields(step, def) {
  if (!def.assetLabel) return "";
  const assetLabel = `${phrase(def.assetLabel)} ${phrase("文件")}`;
  return `
    <div class="asset-row">
      <label class="field span-12">
        <span class="label">${assetLabel}</span>
        <input type="file" accept="image/*" data-step-asset-file="${step.id}" />
        ${step.assetFile ? `<span class="file-token">${icon("image")}${truncate(step.assetFile.name, 28)}</span>` : ""}
      </label>
      <label class="field span-12">
        <span class="label">${phrase("或使用远程 URL")}</span>
        <input type="url" value="${escapeHtml(step.assetUrl || "")}" placeholder="https://example.com/logo.png" data-step-asset-url="${step.id}" />
      </label>
    </div>
  `;
}

function renderStepField(step, field) {
  return `
    <label class="field ${field.span ? `span-${field.span}` : ""}">
      <span class="label">${phrase(field.label)}</span>
      ${renderFieldInput({
        owner: "step",
        stepId: step.id,
        field,
        value: step.params[field.name],
      })}
    </label>
  `;
}

function renderFieldInput({ owner, stepId, field, value }) {
  const attrs = [
    owner === "export" ? `data-export-field="${field.name}"` : `data-step-field="${stepId}:${field.name}"`,
  ];
  if (field.min !== undefined) attrs.push(`min="${field.min}"`);
  if (field.max !== undefined) attrs.push(`max="${field.max}"`);
  if (field.step !== undefined) attrs.push(`step="${field.step}"`);
  if (field.rows !== undefined) attrs.push(`rows="${field.rows}"`);

  if (field.kind === "select") {
    return renderCustomSelectControl(attrs, field.options, value);
  }
  if (field.kind === "textarea") {
    return `<textarea ${attrs.join(" ")}>${escapeHtml(value || "")}</textarea>`;
  }
  if (field.kind === "checkbox") {
    return `<span class="checkbox-wrap"><input type="checkbox" ${attrs.join(" ")} ${value ? "checked" : ""} /><span>${phrase(field.label)}</span></span>`;
  }
  if (field.kind === "color") {
    return `<input type="color" value="${value || "#ffffff"}" ${attrs.join(" ")} />`;
  }
  if (field.kind === "number") {
    return `<input type="number" value="${value ?? 0}" ${attrs.join(" ")} />`;
  }
  if (field.kind === "url") {
    return `<input type="url" value="${escapeHtml(value || "")}" ${attrs.join(" ")} />`;
  }
  return `<input type="text" value="${escapeHtml(value || "")}" ${attrs.join(" ")} />`;
}

function renderResult() {
  if (!elements.resultPreview || !elements.resultMeta || !elements.resultFacts || !elements.downloadLink) return;
  if (!state.result.url) {
    elements.resultPreview.removeAttribute("src");
    elements.resultMeta.textContent = phrase("尚未生成");
    elements.resultFacts.innerHTML = "";
    state.result.compatible = null;
    setPreviewState("result", "idle", "请先上传图片");
    if (elements.resultStatusPill) elements.resultStatusPill.innerHTML = `${icon("spark")}<span>${phrase("待生成")}</span>`;
    elements.downloadLink.classList.add("hidden");
    elements.downloadLink.removeAttribute("href");
    closePreviewModal();
    syncResultPreviewZoomState();
    syncGuideCards();
    return;
  }

  state.result.compatible = null;
  setPreviewState("result", "loading", "正在刷新预览…");
  elements.resultPreview.src = state.result.url;
  elements.resultMeta.textContent = `${state.result.width}×${state.result.height} · ${state.result.format.toUpperCase()} · ${formatBytes(state.result.size)}`;
  elements.resultFacts.innerHTML = [
    `${phrase("格式")}: ${state.result.format.toUpperCase()}`,
    `${phrase("宽度")}: ${state.result.width}`,
    `${phrase("高度")}: ${state.result.height}`,
    `${phrase("大小")}: ${formatBytes(state.result.size)}`,
  ].map((item) => `<span class="fact-chip">${item}</span>`).join("");
  if (elements.resultStatusPill) elements.resultStatusPill.innerHTML = `${icon("spark")}<span>${phrase("预览已更新")}</span>`;
  elements.downloadLink.classList.remove("hidden");
  syncResultPreviewZoomState();
  if (elements.previewModal && !elements.previewModal.classList.contains("hidden")) {
    refreshPreviewModalContent();
  }
  syncGuideCards();
}

function renderActivity() {
  if (!elements.activityLog) return;
  if (!state.logs.length) {
    elements.activityLog.innerHTML = `<div class="activity-item"><strong>${phrase("工作台已就绪")}</strong><span>${phrase("上传图片并开始编排任务流。")}</span></div>`;
    return;
  }

  elements.activityLog.innerHTML = state.logs.map((item) => `
    <article class="activity-item">
      <strong>${item.title}</strong>
      <span>${item.detail}</span>
      <span>${item.at}</span>
    </article>
  `).join("");
}

function renderMetrics() {
  if (!elements.metricStepCount || !elements.metricPreviewMode || !elements.metricExportFormat) return;
  elements.metricStepCount.textContent = String(state.steps.length);
  elements.metricPreviewMode.textContent = state.autoPreview ? phrase("自动") : phrase("手动");
  elements.metricExportFormat.textContent = (state.export.format || "keep").toUpperCase();
}

function renderAll() {
  renderSourcePanelState();
  renderSourceFacts();
  renderFlowSummary();
  renderStepList();
  renderResult();
  renderMetrics();
  renderExportPreview();
  syncGuideCards();
  applyStaticIcons();
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function escapeGoString(value) {
  return JSON.stringify(String(value ?? ""));
}

function formatGoNumber(value, fallback = 0) {
  const number = Number(value);
  return Number.isFinite(number) ? String(number) : String(fallback);
}

function addTrailingComma(block) {
  const lines = block.split("\n");
  if (!lines.length) return block;
  lines[lines.length - 1] = `${lines[lines.length - 1]},`;
  return lines.join("\n");
}

function indentBlock(block, depth = 1) {
  const pad = "  ".repeat(depth);
  return block
    .split("\n")
    .map((line) => `${pad}${line}`)
    .join("\n");
}

function prefixBlock(prefix, block, depth = 0) {
  const pad = "  ".repeat(depth);
  const [firstLine = "", ...restLines] = block.split("\n");
  return [
    `${pad}${prefix}${firstLine}`,
    ...restLines.map((line) => `${pad}${line}`),
  ].join("\n");
}

function parseHexChannels(color) {
  const value = String(color || "").trim().replace(/^#/, "");
  if (!/^[\da-f]{6}$/i.test(value)) return null;
  return [
    Number.parseInt(value.slice(0, 2), 16),
    Number.parseInt(value.slice(2, 4), 16),
    Number.parseInt(value.slice(4, 6), 16),
  ];
}

function formatGoRGBSlice(color) {
  const channels = parseHexChannels(color);
  return channels ? `[]int32{${channels.join(", ")}}` : "nil";
}

function formatGoVipsColor(color) {
  const channels = parseHexChannels(color);
  return channels
    ? `vips.Color{R: ${channels[0]}, G: ${channels[1]}, B: ${channels[2]}, Exist: true}`
    : "vips.Color{}";
}

function goResizeType(mode) {
  const mapping = {
    width: "models.ResizeByWidth",
    height: "models.ResizeByHeight",
    "long-side": "models.ResizeByLongSide",
    "short-side": "models.ResizeByShortSide",
    "small-scale-side": "models.ResizeBySmallScaleSide",
    "big-scale-side": "models.ResizeByBigScaleSide",
    force: "models.ResizeForce",
    "scale-ratio": "models.ResizeByScaleRatio",
  };
  return mapping[mode] || "models.ResizeByWidth";
}

function goAspectRatioType(mode) {
  const mapping = {
    "center-crop": "models.AspectRatioCenterCrop",
    "add-background": "models.AspectRatioAddBackGround",
    "blur-background": "models.AspectRatioGaussianBlurAsBack",
    "smart-crop": "models.AspectRatioSmartCrop",
  };
  return mapping[mode] || "models.AspectRatioCenterCrop";
}

function goRoundType(mode) {
  return mode === "in-circle" ? "models.InCircleRoundType" : "models.RectRoundType";
}

function goAlign(mode) {
  const mapping = {
    left: "models.Left",
    center: "models.Center",
    right: "models.Right",
  };
  return mapping[mode] || "models.Left";
}

function goHybridType(mode) {
  const mapping = {
    "text-left-image-right": "models.TextLeftImgRight",
    "text-right-image-left": "models.TextRightImgLeft",
    "text-top-image-bottom": "models.TextTopImgBottom",
    "text-bottom-image-top": "models.TextBottomImgTop",
    "text-in-image": "models.TextEmbedInImg",
  };
  return mapping[mode] || "models.TextLeftImgRight";
}

function goImageType(format) {
  const mapping = {
    keep: "vips.UNKNOWN",
    "": "vips.UNKNOWN",
    jpeg: "vips.JPEG",
    jpg: "vips.JPEG",
    png: "vips.PNG",
    webp: "vips.WEBP",
    tiff: "vips.TIFF",
    tif: "vips.TIFF",
    gif: "vips.GIF",
    bmp: "vips.BMP",
    heif: "vips.HEIF",
    heic: "vips.HEIF",
    avif: "vips.AVIF",
  };
  return mapping[String(format || "").toLowerCase()] || "vips.UNKNOWN";
}

function goProcessType(type) {
  const mapping = {
    resize: "models.ProcessTypeResize",
    crop: "models.ProcessTypeCrop",
    aspect_ratio: "models.ProcessTypeAspectRatio",
    rotate: "models.ProcessTypeRotate",
    blur: "models.ProcessTypeBlur",
    round: "models.ProcessTypeRound",
    color_space: "models.ProcessTypeColorSpace",
    text_watermark: "models.ProcessTypeTextWatermark",
    image_watermark: "models.ProcessTypeImageWatermark",
    hybrid_watermark: "models.ProcessTypeHybridWatermark",
  };
  return mapping[type] || "models.ProcessTypeResize";
}

function resolveStepAsset(step) {
  if (step.assetUrl?.trim()) return step.assetUrl.trim();
  if (step.assetFile?.name) return `<local-file:${step.assetFile.name}>`;
  return "";
}

function buildExportSnapshot() {
  const steps = state.steps.map((step) => {
    normalizeStepParams(step);
    return {
      id: step.id,
      type: step.type,
      params: structuredClone(step.params),
      assetField: step.assetFile ? `asset-${step.id}` : "",
      assetUrl: step.assetUrl || "",
      assetRef: resolveStepAsset(step),
      usesLocalAsset: Boolean(step.assetFile && !step.assetUrl),
    };
  });

  return {
    effectiveFormat: effectiveExportFormat(),
    request: {
      export: structuredClone(state.export),
      steps: steps.map((step) => ({
        id: step.id,
        type: step.type,
        params: structuredClone(step.params),
        assetField: step.assetField,
        assetUrl: step.assetUrl,
      })),
    },
    steps,
  };
}

function buildResizeStruct(params) {
  return `&models.Resize{
  Type: ${goResizeType(params.mode)},
  CompareSize: ${formatGoNumber(params.compareSize)},
  Width: ${formatGoNumber(params.width)},
  Height: ${formatGoNumber(params.height)},
  Stretch: ${Boolean(params.stretch)},
  ScaleRatio: ${formatGoNumber(params.scaleRatio)},
}`;
}

function buildCropStruct(params) {
  return `&models.Crop{
  Width: ${formatGoNumber(params.width)},
  Height: ${formatGoNumber(params.height)},
  PositionX: ${formatGoNumber(params.positionX)},
  PositionY: ${formatGoNumber(params.positionY)},
  Center: ${Boolean(params.center)},
  SmartCrop: ${Boolean(params.smartCrop)},
}`;
}

function buildAspectRatioStruct(params) {
  return `&models.AspectRatio{
  Type: ${goAspectRatioType(params.mode)},
  WidthRatio: ${formatGoNumber(params.widthRatio)},
  HeightRatio: ${formatGoNumber(params.heightRatio)},
  RGB: ${formatGoRGBSlice(params.backgroundColor)},
  BlurSigma: ${formatGoNumber(params.blurSigma)},
  BlurMarginLeft: ${formatGoNumber(params.blurMarginLeft)},
  BlurMarginTop: ${formatGoNumber(params.blurMarginTop)},
  BlurHorizontalCenter: ${Boolean(params.blurHorizontalCenter)},
  BlurVerticalCenter: ${Boolean(params.blurVerticalCenter)},
  BlurApproximate: ${Boolean(params.blurApproximate)},
}`;
}

function buildRotateStruct(params) {
  return `&models.Rotate{
  Angle: ${formatGoNumber(params.angle)},
}`;
}

function buildBlurStruct(params) {
  return `&models.Blur{
  Sigma: ${formatGoNumber(params.sigma)},
  Approximate: ${Boolean(params.approximate)},
}`;
}

function buildRoundStruct(params) {
  return `&models.Round{
  Circle: ${formatGoNumber(params.circle)},
  Type: ${goRoundType(params.mode)},
}`;
}

function buildColorSpaceStruct(params) {
  return `&models.ColorSpace{
  Brightness: ${formatGoNumber(params.brightness)},
  Contrast: ${formatGoNumber(params.contrast)},
}`;
}

function buildTextWatermarkStruct(params) {
  return `&models.TextWatermark{
  Text: ${escapeGoString(params.text)},
  RGB: ${formatGoRGBSlice(params.color)},
  FontSize: ${formatGoNumber(params.fontSize)},
  Font: ${escapeGoString(params.font)},
  Dissolve: ${formatGoNumber(params.dissolve)},
  Angle: ${formatGoNumber(params.angle)},
  TextAlign: ${goAlign(params.textAlign)},
  PositionX: ${formatGoNumber(params.positionX)},
  PositionY: ${formatGoNumber(params.positionY)},
  HorizontalCenter: ${Boolean(params.horizontalCenter)},
  VerticalCenter: ${Boolean(params.verticalCenter)},
  RelativePosition: ${Boolean(params.relativePosition)},
  Replicate: ${Boolean(params.replicate)},
  HorizontalMargin: ${formatGoNumber(params.horizontalMargin)},
  VerticalMargin: ${formatGoNumber(params.verticalMargin)},
  XCount: ${formatGoNumber(params.xCount)},
  YCount: ${formatGoNumber(params.yCount)},
  XTextRatio: ${formatGoNumber(params.xTextRatio)},
}`;
}

function buildImageWatermarkStruct(step) {
  return `&models.ImageWatermark{
  WatermarkURL: ${escapeGoString(step.assetRef)},
  PositionX: ${formatGoNumber(step.params.positionX)},
  PositionY: ${formatGoNumber(step.params.positionY)},
  Dissolve: ${formatGoNumber(step.params.dissolve)},
  HorizontalCenter: ${Boolean(step.params.horizontalCenter)},
  VerticalCenter: ${Boolean(step.params.verticalCenter)},
  RelativePosition: ${Boolean(step.params.relativePosition)},
  XRatio: ${formatGoNumber(step.params.xRatio)},
  YRatio: ${formatGoNumber(step.params.yRatio)},
}`;
}

function buildHybridWatermarkStruct(step) {
  return `&models.HybridWatermark{
  WatermarkURL: ${escapeGoString(step.assetRef)},
  Text: ${escapeGoString(step.params.text)},
  RGB: ${formatGoRGBSlice(step.params.color)},
  FontSize: ${formatGoNumber(step.params.fontSize)},
  Font: ${escapeGoString(step.params.font)},
  Dissolve: ${formatGoNumber(step.params.dissolve)},
  PositionX: ${formatGoNumber(step.params.positionX)},
  PositionY: ${formatGoNumber(step.params.positionY)},
  HorizontalCenter: ${Boolean(step.params.horizontalCenter)},
  VerticalCenter: ${Boolean(step.params.verticalCenter)},
  RelativePosition: ${Boolean(step.params.relativePosition)},
  Gap: ${formatGoNumber(step.params.gap)},
  XRatio: ${formatGoNumber(step.params.xRatio)},
  TextAlign: ${goAlign(step.params.textAlign)},
  HybridAlign: ${goAlign(step.params.hybridAlign)},
  Type: ${goHybridType(step.params.mode)},
}`;
}

function buildFlowInfoLiteral(step) {
  const structMapping = {
    resize: ["Resize: ", buildResizeStruct(step.params)],
    crop: ["Crop: ", buildCropStruct(step.params)],
    aspect_ratio: ["AspectRatio: ", buildAspectRatioStruct(step.params)],
    rotate: ["Rotate: ", buildRotateStruct(step.params)],
    blur: ["Blur: ", buildBlurStruct(step.params)],
    round: ["Round: ", buildRoundStruct(step.params)],
    color_space: ["ColorSpace: ", buildColorSpaceStruct(step.params)],
    text_watermark: ["TextWatermark: ", buildTextWatermarkStruct(step.params)],
    image_watermark: ["ImageWatermark: ", buildImageWatermarkStruct(step)],
    hybrid_watermark: ["HybridWatermark: ", buildHybridWatermarkStruct(step)],
  };

  const [prefix = "", block = "&models.Resize{}"] = structMapping[step.type] || [];
  return `{
  Type: ${goProcessType(step.type)},
${addTrailingComma(prefixBlock(prefix, block, 1))}
}`;
}

function buildFlowInfosLiteral(snapshot) {
  if (!snapshot.steps.length) return "[]*models.FlowInfo{}";
  return `[]*models.FlowInfo{
${snapshot.steps.map((step) => indentBlock(buildFlowInfoLiteral(step), 1)).join(",\n")}
}`;
}

function buildExportConfigLiteral(exportConfig) {
  return `vips.ExportConfig{
  Speed: ${formatGoNumber(exportConfig.speed)},
  Interlace: ${Boolean(exportConfig.interlace)},
  Quality: ${formatGoNumber(exportConfig.quality)},
  Lossless: ${Boolean(exportConfig.lossless)},
  Palette: ${Boolean(exportConfig.palette)},
  SmartSubSample: ${Boolean(exportConfig.smartSubSample)},
  MaxSizeLimit: ${formatGoNumber(exportConfig.maxSizeLimit)},
  StripMetadata: ${Boolean(exportConfig.stripMetadata)},
  AutoRotate: ${Boolean(exportConfig.autoRotate)},
  Type: ${goImageType(exportConfig.format)},
  Background: ${formatGoVipsColor(exportConfig.backgroundColor)},
}`;
}

function buildProcessInfoLiteral(snapshot = buildExportSnapshot()) {
  return `&models.ImageProcessInfo{
${addTrailingComma(prefixBlock("FlowInfos: ", buildFlowInfosLiteral(snapshot), 1))}
${addTrailingComma(prefixBlock("Export: ", buildExportConfigLiteral(snapshot.request.export), 1))}
}`;
}

function outputExtension(format) {
  switch (String(format || "").toLowerCase()) {
    case "jpeg":
      return "jpg";
    case "tiff":
      return "tiff";
    case "png":
    case "webp":
    case "avif":
    case "heif":
    case "gif":
    case "bmp":
      return String(format).toLowerCase();
    default:
      return "jpg";
  }
}

function buildCodePreview(snapshot = buildExportSnapshot()) {
  const extension = outputExtension(snapshot.effectiveFormat || state.export.format || inferSourceFormat(state.sourceFile) || "jpeg");
  const localAssetNotice = snapshot.steps.some((step) => step.usesLocalAsset)
    ? "  // Replace any <local-file:...> placeholder below with your own asset path or URL before running.\n\n"
    : "";

  return `package main

import (
  "log"
  "os"

  "github.com/hpsyche/image-process-ppl/models"
  pplvips "github.com/hpsyche/image-process-ppl/ppl"
  "github.com/hpsyche/image-process-ppl/vips"
)

func main() {
  input, err := os.ReadFile("input.jpg")
  if err != nil {
    log.Fatal(err)
  }

  processor := pplvips.NewProcessor()
  meta, err := processor.Metadata(input)
  if err != nil {
    log.Fatal(err)
  }

${localAssetNotice}  processInfo := ${indentBlock(buildProcessInfoLiteral(snapshot), 1).trimStart()}

  result, err := processor.Process(meta, processInfo)
  if err != nil {
    log.Fatal(err)
  }

  if err := os.WriteFile("output.${extension}", result.Data, 0o644); err != nil {
    log.Fatal(err)
  }
}`;
}

function buildExportPreviewValue() {
  const snapshot = buildExportSnapshot();
  if (state.exportPreviewKind === "struct") {
    return buildProcessInfoLiteral(snapshot);
  }
  if (state.exportPreviewKind === "code") {
    return buildCodePreview(snapshot);
  }
  return JSON.stringify(snapshot.request, null, 2);
}

function renderExportPreviewButtons() {
  elements.exportPreviewButtons.forEach((button) => {
    button.classList.toggle("is-active", button.dataset.exportPreviewKind === state.exportPreviewKind);
  });
  if (elements.exportModalTitle) {
    elements.exportModalTitle.textContent = exportKindLabel();
  }
}

function renderExportPreview() {
  if (!elements.exportPreview) return;
  const previewValue = buildExportPreviewValue();
  ensureExportPreviewEditor();
  if (state.exportPreviewEditor) {
    state.exportPreviewEditor.setOption("mode", editorModeForExportKind(state.exportPreviewKind));
    if (state.exportPreviewEditor.getValue() !== previewValue) {
      state.exportPreviewEditor.setValue(previewValue);
    }
  } else {
    elements.exportPreview.textContent = previewValue;
  }
  renderExportPreviewButtons();
  if (elements.copyExportButton) {
    elements.copyExportButton.disabled = !previewValue.trim();
  }
}

async function copyTextToClipboard(text) {
  if (navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(text);
    return;
  }

  const helper = document.createElement("textarea");
  helper.value = text;
  helper.setAttribute("readonly", "");
  helper.style.position = "absolute";
  helper.style.left = "-9999px";
  document.body.appendChild(helper);
  helper.select();
  document.execCommand("copy");
  document.body.removeChild(helper);
}

function setExportField(name, rawValue, isCheckbox = false) {
  state.export[name] = isCheckbox ? Boolean(rawValue) : rawValue;
  if (name === "format") {
    state.onboarding.exportFormatPicked = true;
  }
  if (name === "format" || name === "lossless" || name === "palette") {
    syncExportControls();
  } else {
    renderMetrics();
    renderExportPreview();
  }
  syncGuideCards();
  maybeSchedulePreview();
}

function parseByField(field, rawValue, isCheckbox) {
  if (field.kind === "checkbox") return Boolean(isCheckbox ? rawValue : false);
  if (field.kind === "number") return Number(rawValue || 0);
  return rawValue;
}

function updateStepField(stepId, fieldName, rawValue, isCheckbox = false, rerender = true) {
  const step = state.steps.find((item) => item.id === stepId);
  if (!step) return;
  const field = stepDef(step.type).fields.find((item) => item.name === fieldName);
  if (!field) return;
  step.params[fieldName] = parseByField(field, rawValue, isCheckbox);
  normalizeStepParams(step);
  if (rerender) {
    renderStepList();
    renderFlowSummary();
    applyStaticIcons();
  } else {
    renderExportPreview();
  }
  maybeSchedulePreview();
}

function addStep(type) {
  const step = createStep(type);
  normalizeStepParams(step);
  state.steps.push(step);
  renderFlowSummary();
  renderStepList();
  renderMetrics();
  applyStaticIcons();
  pushLog("新增步骤", `${stepDef(type).label} 已加入任务流`);
  maybeSchedulePreview();
}

function moveStep(stepId, direction) {
  const index = state.steps.findIndex((item) => item.id === stepId);
  if (index === -1) return;
  const target = direction === "up" ? index - 1 : index + 1;
  if (target < 0 || target >= state.steps.length) return;
  [state.steps[index], state.steps[target]] = [state.steps[target], state.steps[index]];
  renderFlowSummary();
  renderStepList();
  applyStaticIcons();
  pushLog("调整顺序", `步骤已${direction === "up" ? "上移" : "下移"}`);
  maybeSchedulePreview();
}

function duplicateStep(stepId) {
  const index = state.steps.findIndex((item) => item.id === stepId);
  if (index === -1) return;
  const clone = {
    ...state.steps[index],
    id: `step-${Date.now()}-${Math.random().toString(16).slice(2, 8)}`,
    params: structuredClone(state.steps[index].params),
  };
  normalizeStepParams(clone);
  state.steps.splice(index + 1, 0, clone);
  renderFlowSummary();
  renderStepList();
  renderMetrics();
  applyStaticIcons();
  pushLog("复制步骤", `${stepDef(clone.type).label} 已复制`);
  maybeSchedulePreview();
}

function toggleStepCollapse(stepId) {
  const step = state.steps.find((item) => item.id === stepId);
  if (!step) return;
  step.collapsed = !step.collapsed;
  renderStepList();
  applyStaticIcons();
}

function deleteStep(stepId) {
  const index = state.steps.findIndex((item) => item.id === stepId);
  if (index === -1) return;
  const [removed] = state.steps.splice(index, 1);
  renderFlowSummary();
  renderStepList();
  renderMetrics();
  applyStaticIcons();
  pushLog("删除步骤", `${stepDef(removed.type).label} 已移除`);
  maybeSchedulePreview();
}

function changeStepType(stepId, nextType) {
  const step = state.steps.find((item) => item.id === stepId);
  if (!step) return;
  const def = stepDef(nextType);
  step.type = nextType;
  step.params = structuredClone(def.defaults);
  step.assetFile = null;
  step.assetUrl = "";
  normalizeStepParams(step);
  renderFlowSummary();
  renderStepList();
  applyStaticIcons();
  pushLog("切换步骤类型", `步骤已改为 ${def.label}`);
  maybeSchedulePreview();
}

function serializeRequest() {
  return {
    export: state.export,
    steps: state.steps.map((step) => ({
      id: step.id,
      type: step.type,
      params: (() => {
        normalizeStepParams(step);
        return step.params;
      })(),
      assetField: step.assetFile ? `asset-${step.id}` : "",
      assetUrl: step.assetUrl || "",
    })),
  };
}

function fileSignature(file) {
  if (!file) return "";
  return [file.name, file.size, file.type, file.lastModified].join(":");
}

function requestFingerprint() {
  return JSON.stringify({
    source: fileSignature(state.sourceFile),
    export: state.export,
    steps: state.steps.map((step) => ({
      type: step.type,
      params: step.params,
      assetFile: fileSignature(step.assetFile),
      assetUrl: step.assetUrl || "",
    })),
  });
}

function revokeResultUrl() {
  if (state.result.url) {
    URL.revokeObjectURL(state.result.url);
    state.result.url = "";
  }
}

async function processImage(mode = "manual") {
  if (!state.sourceFile) {
    updateStatus("请先上传一张源图。", "error");
    return;
  }

  const fingerprint = requestFingerprint();
  if (mode === "auto" && fingerprint === state.lastSuccessfulFingerprint && state.result.url) {
    return;
  }

  const token = ++state.requestToken;
  cancelActiveRequest();

  const payload = serializeRequest();
  const body = new FormData();
  body.set("image", state.sourceFile);
  body.set("request", JSON.stringify(payload));

  state.steps.forEach((step) => {
    if (step.assetFile) {
      body.set(`asset-${step.id}`, step.assetFile);
    }
  });

  const controller = new AbortController();
  state.activeController = controller;
  if (elements.processButton) elements.processButton.disabled = true;
  updateStatus(mode === "auto" ? "自动预览正在刷新…" : "正在渲染预览…");

  try {
    const response = await fetch("/api/process", {
      method: "POST",
      body,
      signal: controller.signal,
    });

    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || `处理失败 (${response.status})`);
    }

    const blob = await response.blob();
    if (token !== state.requestToken) {
      return;
    }

    revokeResultUrl();
    state.result.url = URL.createObjectURL(blob);
    state.result.format = response.headers.get("X-Image-Format") || "bin";
    state.result.width = response.headers.get("X-Image-Width") || "-";
    state.result.height = response.headers.get("X-Image-Height") || "-";
    state.result.size = Number(response.headers.get("X-Image-Size") || blob.size);
    state.lastSuccessfulFingerprint = fingerprint;

    if (elements.downloadLink) {
      elements.downloadLink.href = state.result.url;
      elements.downloadLink.download = `processed-image.${state.result.format}`;
    }

    renderResult();
    updateStatus("预览已更新，可以继续调参或直接下载。", "success");
    pushLog("渲染完成", `${state.result.width}×${state.result.height} · ${state.result.format.toUpperCase()}`);
  } catch (error) {
    if (error.name === "AbortError") {
      return;
    }
    console.error(error);
    updateStatus(error.message || "处理失败，请检查参数。", "error");
    pushLog("渲染失败", error.message || "未知错误");
  } finally {
    if (state.activeController === controller) {
      state.activeController = null;
    }
    if (token === state.requestToken) {
      if (elements.processButton) elements.processButton.disabled = false;
    }
  }
}

function maybeSchedulePreview() {
  if (!state.autoPreview || !state.sourceFile) return;
  clearPreviewTimer();
  state.previewTimer = window.setTimeout(() => {
    processImage("auto");
  }, 420);
}

function resetWorkbench() {
  clearPreviewTimer();
  cancelActiveRequest();
  revokeResultUrl();
  setSourceFile(null);
  state.sourceDragDepth = 0;
  state.steps = [];
  state.logs = [];
  state.autoPreview = true;
  state.requestToken = 0;
  state.lastSuccessfulFingerprint = "";
  state.result = {
    url: "",
    format: "",
    width: "",
    height: "",
    size: 0,
    compatible: null,
  };
  state.export = structuredClone(EXPORT_DEFAULTS);
  state.exportPreviewKind = "json";
  state.onboarding.exportFormatPicked = false;
  closeCodeExportMenu();
  closeExportModal();
  closePreviewModal();

  if (elements.form) elements.form.reset();
  if (elements.autoPreview) elements.autoPreview.checked = true;
  setUploadStageDragState(false);
  syncExportControls();
  renderAll();
  renderActivity();
  updateStatus("工作台已重置，等待新的图片和任务流。");
  applyStaticIcons();
}

function bindEvents() {
  elements.form.addEventListener("click", (event) => {
    const option = event.target.closest("[data-custom-select-option]");
    if (option) {
      const customSelect = option.closest(".custom-select");
      const nativeSelect = customSelect?.querySelector(".custom-select-native");
      if (!customSelect || !nativeSelect) return;
      const nextValue = option.dataset.customSelectOption;
      const label = customSelect.querySelector(".custom-select-value");
      if (label) label.textContent = option.textContent || nextValue;
      customSelect.querySelectorAll(".custom-select-option").forEach((node) => {
        node.classList.toggle("is-active", node === option);
      });
      if (nativeSelect.value !== nextValue) {
        nativeSelect.value = nextValue;
        nativeSelect.dispatchEvent(new Event("change", { bubbles: true }));
      }
      closeCustomSelects();
      return;
    }

    const codeExportTrigger = event.target.closest("#code-export-trigger");
    if (codeExportTrigger) {
      closeCustomSelects();
      toggleCodeExportMenu();
      return;
    }

    const previewKindButton = event.target.closest("[data-export-preview-kind]");
    if (previewKindButton) {
      state.exportPreviewKind = previewKindButton.dataset.exportPreviewKind;
      closeCodeExportMenu();
      closeCustomSelects();
      openExportModal();
      return;
    }

    const modalCloseTarget = event.target.closest("[data-export-modal-close]");
    if (modalCloseTarget) {
      closeExportModal();
      return;
    }

    const trigger = event.target.closest("[data-custom-select-trigger]");
    if (trigger) {
      const customSelect = trigger.closest(".custom-select");
      const willOpen = !customSelect.classList.contains("is-open");
      closeCustomSelects(customSelect);
      customSelect.classList.toggle("is-open", willOpen);
      trigger.setAttribute("aria-expanded", willOpen ? "true" : "false");
      return;
    }

    if (!event.target.closest(".custom-select")) {
      closeCustomSelects();
    }

    if (!event.target.closest(".dock-menu")) {
      closeCodeExportMenu();
    }
  });

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      closePreviewModal();
      closeExportModal();
      closeCodeExportMenu();
      closeCustomSelects();
    }
  });

  elements.localeButtons.forEach((button) => {
    button.addEventListener("click", () => {
      setLocale(button.dataset.localeSwitch);
    });
  });

  elements.sourceInput.addEventListener("click", () => {
    elements.sourceInput.value = "";
  });

  elements.sourceInput.addEventListener("change", (event) => {
    const file = event.target.files?.[0] || null;
    commitSourceFile(file);
  });

  elements.sourcePreview.addEventListener("error", () => {
    state.sourcePreviewCompatible = false;
    state.sourceDimensions = null;
    setPreviewState("source", "error", "当前格式不兼容，无法直接预览");
    renderSourceFacts();
    updateStatus("当前浏览器无法直接预览这张原图，但仍可继续尝试处理。", "error");
  });

  elements.sourcePreview.addEventListener("load", () => {
    if (!elements.sourcePreview.naturalWidth) return;
    state.sourcePreviewCompatible = true;
    state.sourceDimensions = {
      width: elements.sourcePreview.naturalWidth,
      height: elements.sourcePreview.naturalHeight,
    };
    setPreviewState("source", "ready", "");
    renderSourceFacts();
  });

  elements.resultPreview.addEventListener("error", () => {
    state.result.compatible = false;
    setPreviewState("result", "error", "当前输出格式不兼容，无法在页面内预览");
    closePreviewModal();
  });

  elements.resultPreview.addEventListener("load", () => {
    state.result.compatible = true;
    setPreviewState("result", "ready", "");
    if (elements.previewModal && !elements.previewModal.classList.contains("hidden")) {
      refreshPreviewModalContent();
    }
  });

  if (elements.resultPreviewFrame) {
    elements.resultPreviewFrame.addEventListener("click", () => {
      openPreviewModal();
    });

    elements.resultPreviewFrame.addEventListener("keydown", (event) => {
      if (event.key !== "Enter" && event.key !== " ") return;
      if (!isResultPreviewZoomable()) return;
      event.preventDefault();
      openPreviewModal();
    });
  }

  elements.closePreviewModalButtons.forEach((button) => {
    button.addEventListener("click", () => {
      closePreviewModal();
    });
  });

  if (elements.addStepButton && elements.stepTypeSelect) {
    elements.addStepButton.addEventListener("click", () => {
      addStep(elements.stepTypeSelect.value);
    });
  }

  if (elements.quickAddGrid) {
    elements.quickAddGrid.addEventListener("click", (event) => {
      const button = event.target.closest("[data-add-type]");
      if (!button) return;
      addStep(button.dataset.addType);
    });
  }

  if (elements.sourceUploadStage) {
    elements.sourceUploadStage.addEventListener("click", (event) => {
      if (!event.target.closest(".source-frame")) return;
      elements.sourceInput.click();
    });

    elements.sourceUploadStage.addEventListener("dragenter", (event) => {
      event.preventDefault();
      state.sourceDragDepth += 1;
      setUploadStageDragState(true);
    });

    elements.sourceUploadStage.addEventListener("dragover", (event) => {
      event.preventDefault();
      setUploadStageDragState(true);
    });

    elements.sourceUploadStage.addEventListener("dragleave", (event) => {
      event.preventDefault();
      state.sourceDragDepth = Math.max(0, state.sourceDragDepth - 1);
      if (state.sourceDragDepth === 0) {
        setUploadStageDragState(false);
      }
    });

    elements.sourceUploadStage.addEventListener("drop", (event) => {
      event.preventDefault();
      state.sourceDragDepth = 0;
      setUploadStageDragState(false);
      const file = event.dataTransfer?.files?.[0];
      if (!file) return;
      if (!file.type.startsWith("image/")) {
        updateStatus("拖入的文件不是图片，请重新选择。", "error");
        return;
      }
      commitSourceFile(file, "拖入源图");
    });
  }

  elements.stepList.addEventListener("click", (event) => {
    const assetInput = event.target.closest("[data-step-asset-file]");
    if (assetInput) {
      assetInput.value = "";
      return;
    }

    const actionButton = event.target.closest("[data-step-action]");
    if (!actionButton) return;
    const { stepAction, stepId } = actionButton.dataset;
    if (stepAction === "toggle-collapse") toggleStepCollapse(stepId);
    if (stepAction === "up" || stepAction === "down") moveStep(stepId, stepAction);
    if (stepAction === "duplicate") duplicateStep(stepId);
    if (stepAction === "delete") deleteStep(stepId);
  });

  elements.stepList.addEventListener("change", (event) => {
    const typeSelect = event.target.closest("[data-step-type]");
    if (typeSelect) {
      changeStepType(typeSelect.dataset.stepType, typeSelect.value);
      return;
    }

    const assetInput = event.target.closest("[data-step-asset-file]");
    if (assetInput) {
      const step = state.steps.find((item) => item.id === assetInput.dataset.stepAssetFile);
      if (!step) return;
      step.assetFile = assetInput.files?.[0] || null;
      renderStepList();
      applyStaticIcons();
      renderExportPreview();
      pushLog("更新步骤资产", step.assetFile ? truncate(step.assetFile.name, 24) : "已清空文件");
      maybeSchedulePreview();
      return;
    }

    const fieldInput = event.target.closest("[data-step-field]");
    if (!fieldInput) return;
    const [stepId, fieldName] = fieldInput.dataset.stepField.split(":");
    updateStepField(stepId, fieldName, fieldInput.type === "checkbox" ? fieldInput.checked : fieldInput.value, fieldInput.type === "checkbox");
  });

  elements.stepList.addEventListener("input", (event) => {
    const assetUrlInput = event.target.closest("[data-step-asset-url]");
    if (assetUrlInput) {
      const step = state.steps.find((item) => item.id === assetUrlInput.dataset.stepAssetUrl);
      if (!step) return;
      step.assetUrl = assetUrlInput.value.trim();
      renderExportPreview();
      maybeSchedulePreview();
      return;
    }

    const fieldInput = event.target.closest("[data-step-field]");
    if (!fieldInput || fieldInput.type === "checkbox" || fieldInput.tagName === "SELECT") return;
    const [stepId, fieldName] = fieldInput.dataset.stepField.split(":");
    updateStepField(stepId, fieldName, fieldInput.value, false, false);
  });

  elements.exportFields.addEventListener("change", (event) => {
    const field = event.target.closest("[data-export-field]");
    if (!field) return;
    const exportField = EXPORT_FIELDS.find((item) => item.name === field.dataset.exportField);
    if (!exportField) return;
    setExportField(exportField.name, parseByField(exportField, field.value, field.type === "checkbox"), field.type === "checkbox");
  });

  elements.exportFields.addEventListener("input", (event) => {
    const field = event.target.closest("[data-export-field]");
    if (!field || field.type === "checkbox" || field.tagName === "SELECT") return;
    const exportField = EXPORT_FIELDS.find((item) => item.name === field.dataset.exportField);
    if (!exportField) return;
    setExportField(exportField.name, parseByField(exportField, field.value, false));
  });

  elements.exportToggleInputs.forEach((input) => {
    input.addEventListener("change", (event) => {
      const target = event.currentTarget;
      setExportField(target.dataset.exportField, target.checked, true);
    });
  });

  elements.autoPreview.addEventListener("change", () => {
    state.autoPreview = elements.autoPreview.checked;
    renderMetrics();
    updateStatus(state.autoPreview ? "自动预览已开启，改动会自动刷新。" : "自动预览已关闭，请手动点击渲染预览。");
    pushLog("切换预览模式", state.autoPreview ? "自动预览" : "手动预览");
    if (state.autoPreview) maybeSchedulePreview();
  });

  elements.form.addEventListener("submit", (event) => {
    event.preventDefault();
    processImage("manual");
  });

  elements.resetButton.addEventListener("click", () => {
    resetWorkbench();
  });

  if (elements.copyExportButton) {
    elements.copyExportButton.addEventListener("click", async () => {
      try {
        await copyTextToClipboard(buildExportPreviewValue());
        updateStatus("导出内容已复制到剪贴板。", "success");
        pushLog("复制导出", state.exportPreviewKind === "json" ? "参数 JSON" : state.exportPreviewKind === "struct" ? "处理 Struct" : "处理代码");
      } catch (error) {
        console.error(error);
        updateStatus("复制失败，请手动选择内容复制。", "error");
      }
    });
  }

  window.addEventListener("beforeunload", () => {
    revokeResultUrl();
    if (state.sourceObjectUrl) URL.revokeObjectURL(state.sourceObjectUrl);
  });
}

function init() {
  applyDocumentI18n();
  setSourceFile(null);
  renderStepSelect();
  renderQuickAdd();
  syncExportControls();
  renderAll();
  renderActivity();
  applyStaticIcons();
  bindEvents();
  updateStatus("等待图片上传");
}

init();
