class Solver {
    static final long MOD = 998244353;
    static final int ANY = -1;
    record Key(int len, int top, int left, int right, int mode) {}
    static java.util.HashMap<Key,long[]> memo = new java.util.HashMap<>();
    static long[][] patterns = new long[124][4];

    static int reduceMask(int v, int bit) {
        return v == ANY || (v & bit) != 0 ? ANY : v >> 1;
    }

    static long accepts(int v, int x) {
        return v == ANY || (v & x) != 0 ? 1 : 0;
    }

    // Each cache entry contains the answers for lengths 1 through len.
    static long[] row(int len, int top, int left, int right, int mode) {
        Key key = new Key(len,top,left,right,mode);
        long[] result = memo.get(key);
        if (result != null) return result;
        result = new long[len+1];
        if (left == 0 || right == 0) return result;
        if (top == 0) {
            result[1] = left == ANY && right == ANY ? 1 : 0;
        } else if (mode == 1) {
            for (int pair = 0; pair < 4; ++pair) {
                int a = reduceMask(left, pair >> 1);
                int b = reduceMask(right, pair & 1);
                long[] child = row(len,top/2,a,b,0);
                for (int k = 1; k <= len; ++k)
                    result[k] = (result[k] + patterns[k][pair]*child[k]) % MOD;
            }
        } else if (top % 2 == 0) {
            long[] base = row(len,top-1,left,right,0);
            long[] u = row(len,top-1,left,top,0);
            long[] v = left == top ? result : row(len,top,top,right,0);
            long first = accepts(left,top), last = accepts(right,top);
            for (int k = 1; k <= len; ++k) {
                long total = base[k];
                for (int i = 0; i < k; ++i) {
                    int j = k-1-i;
                    long x = i == 0 ? first : u[i];
                    long y = j == 0 ? last : v[j];
                    total = (total + x*y) % MOD;
                }
                result[k] = total;
            }
        } else {
            long[] base = row(len,top,left,right,1);
            long[] u = row(len,top,left,1,1);
            long[] v = left == 1 ? result : row(len,top,1,right,0);
            for (int k = 1; k <= len; ++k) {
                long total = base[k];
                for (int i = 1; i < k; ++i)
                    total = (total + u[i]*v[k-i]) % MOD;
                result[k] = total;
            }
        }
        memo.put(key,result);
        return result;
    }

    static long dp(int len, int top, int left, int right, int mode) {
        return row(len,top,left,right,mode)[len];
    }

    static long solve(int n, int bound) {
        patterns[1][0] = patterns[1][3] = 1;
        for (int i = 2; i <= n; ++i) {
            for (int j = 0; j <= 2; j += 2) {
                patterns[i][j] = (patterns[i-1][j]+patterns[i-1][j+1]) % MOD;
                patterns[i][j+1] = patterns[i-1][j];
            }
        }
        return dp(n,bound,ANY,ANY,0);
    }

    public static void main(String[] args) {
        System.out.println(solve(123, 123456789));
    }
}
