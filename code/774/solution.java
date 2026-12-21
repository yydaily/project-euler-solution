class Solver {
    static final long MOD = 998244353;
    static final int ANY = -1;
    record Key(int len, int top, int left, int right, int mode) {}
    static java.util.HashMap<Key,Long> memo = new java.util.HashMap<>();
    static long[][] patterns = new long[124][4];

    static int reduceMask(int v, int bit) {
        return v == ANY || (v & bit) != 0 ? ANY : v >> 1;
    }

    static long accepts(int v, int x) {
        return v == ANY || (v & x) != 0 ? 1 : 0;
    }

    // Mode 1 forbids an odd-odd edge, mode 0 counts all valid segments.
    static long dp(int len, int top, int left, int right, int mode) {
        if (left == 0 || right == 0) return 0;
        if (top == 0) return len == 1 && left == ANY && right == ANY ? 1 : 0;
        Key key = new Key(len,top,left,right,mode);
        if (memo.containsKey(key)) return memo.get(key);
        long total = 0;
        if (mode == 1) {
            for (int pair = 0; pair < 4; ++pair) {
                int a = reduceMask(left, pair >> 1);
                int b = reduceMask(right, pair & 1);
                total = (total + patterns[len][pair]*dp(len,top/2,a,b,0)) % MOD;
            }
        } else if (top % 2 == 0) {
            total = dp(len,top-1,left,right,0);
            for (int i = 0; i < len; ++i) {
                int j = len-1-i;
                long a = i == 0 ? accepts(left,top) : dp(i,top-1,left,top,0);
                long b = j == 0 ? accepts(right,top) : dp(j,top,top,right,0);
                total = (total + a*b) % MOD;
            }
        } else {
            total = dp(len,top,left,right,1);
            for (int i = 1; i < len; ++i)
                total = (total + dp(i,top,left,1,1)*dp(len-i,top,1,right,0)) % MOD;
        }
        memo.put(key,total);
        return total;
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
