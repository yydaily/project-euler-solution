class Solver {
    static final long mod = 1000000007;
    static final int W = 64;
    static int[][] freq;

    static void catalog(int w) {
        for (int a = 1; a < w; ++a) {
            for (int b = a; b < w-a; ++b) {
                int[] low = new int[a*b], high = new int[a*b];
                for (int k = 1; k <= w-a-b; ++k) {
                    for (int i = 0; i < a; ++i) {
                        for (int j = 0; j < b; ++j) {
                            int z = i*b+j;
                            int r = j > 0 ? z-1 : z+b-1;
                            int d = i > 0 ? z-b : z+(a-1)*b;
                            int hi = (j == 0 && k == 1) ? -10000 : low[r]+1;
                            int lo = (i == 0 && k == 1) ? 10000 : high[d]-1;
                            if (hi <= lo) lo = hi = Math.max(hi, Math.min(0, lo));

                            if (i == a-1 && j == b-1) {
                                // Index zero denotes integers. Other indices are width + 1.
                                if (lo == hi) {
                                    ++freq[0][W+lo];
                                    if (a != b) ++freq[0][W-lo];
                                } else {
                                    if (low[r] != high[r] || low[d] != high[d] || hi < lo+2)
                                        throw new AssertionError("unexpected switch");
                                    ++freq[hi-lo-1][W+lo+1];
                                    if (a != b) ++freq[hi-lo-1][W-hi+1];
                                }
                            }
                            low[z] = lo;
                            high[z] = hi;
                        }
                    }
                }
            }
        }
    }

    static long choose(int n, int t) {
        long v = 1;
        for (int j = 1; j <= t; ++j) v = v*(n-j+1)/j;
        return v;
    }

    static long solve(int m, int w) {
        freq = new int[W+2][2*W+1];
        catalog(w);
        int mid = m*W;
        long[][] dp = new long[m+1][2*mid+1];
        dp[0][mid] = 1;
        long answer = 0;
        for (int h = W+1; h >= 0; --h) {
            for (int t = m-1; t >= 0; --t) {
                long[] curr = dp[t];
                for (int n = t+1; n <= m; ++n) {
                    int bonus = h > 0 && n%2 == 1 ? h-1 : 0;
                    long[] next = new long[2*mid+1];
                    for (int b = -W; b <= W; ++b) {
                        int count = freq[h][W+b];
                        if (count == 0) continue;
                        for (int i = mid-(n-1)*W; i <= mid+(n-1)*W; ++i)
                            next[i+b+bonus] += curr[i]*count;
                    }
                    long ways = choose(n, t);
                    for (int i = mid-n*W; i <= mid+n*W; ++i) {
                        next[i] %= mod;
                        if (h > 0) dp[n][i] = (dp[n][i] + next[i]*ways) % mod;
                        else if (n == m && i+t%2 > mid) answer += next[i]*ways;
                    }
                    curr = next;
                }
            }
        }
        for (int i = mid+1-m%2; i <= 2*mid; ++i) answer += dp[m][i];
        return answer % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(8, 64));
    }
}
