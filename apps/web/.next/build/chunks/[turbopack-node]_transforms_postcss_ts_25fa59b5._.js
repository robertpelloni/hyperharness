module.exports = [
"[turbopack-node]/transforms/postcss.ts { CONFIG => \"[project]/workspace/hyperharness/apps/web/postcss.config.js_.loader.mjs [postcss] (ecmascript)\" } [postcss] (ecmascript, async loader)", ((__turbopack_context__) => {

__turbopack_context__.v((parentImport) => {
    return Promise.all([
  "chunks/3b0ee__pnpm_710504b3._.js",
  "chunks/[root-of-the-server]__ecd0bf43._.js"
].map((chunk) => __turbopack_context__.l(chunk))).then(() => {
        return parentImport("[turbopack-node]/transforms/postcss.ts { CONFIG => \"[project]/workspace/hyperharness/apps/web/postcss.config.js_.loader.mjs [postcss] (ecmascript)\" } [postcss] (ecmascript)");
    });
});
}),
];