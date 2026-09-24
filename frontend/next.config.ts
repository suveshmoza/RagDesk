import type { NextConfig } from 'next';

const apiProxyTarget = (process.env.API_PROXY_TARGET || 'http://localhost:8080').replace(/\/$/, '');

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
  async rewrites() {
    return [
      {
        source: '/api/:path*',
        destination: `${apiProxyTarget}/api/:path*`,
      },
      {
        source: '/health/:path*',
        destination: `${apiProxyTarget}/health/:path*`,
      },
    ];
  },
};

export default nextConfig;
