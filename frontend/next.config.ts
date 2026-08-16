import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  reactStrictMode: true,
  output: 'standalone',
  // Docker build fails without this
  outputFileTracingIncludes: {
    '/*': ['./node_modules/@swc/helpers/**/*'],
  },
  experimental: {
    useTypeScriptCli: true,
  },
};

export default nextConfig;
