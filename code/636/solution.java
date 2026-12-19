class Solver {
    static final int MOD = 1000000007;
    static final int[] weights = {2,2,3,3,3,4,4,4,4};
    static int[] sums = new int[10], sizes = new int[10];
    static java.util.Map<String,Integer> patterns = new java.util.HashMap<>();

    static void visit(int i, int groups, int coefficient) {
        if (i == 9) {
            char[] key = new char[groups+1];
            key[0] = 1;
            for (int j = 0; j < groups; ++j) key[j+1] = (char)sums[j];
            java.util.Arrays.sort(key);
            patterns.merge(new String(key), coefficient, Integer::sum);
            return;
        }
        for (int j = 0; j < groups; ++j) {
            sums[j] += weights[i];
            int old = sizes[j]++;
            visit(i+1, groups, -coefficient*old);
            --sizes[j];
            sums[j] -= weights[i];
        }
        sums[groups] = weights[i];
        sizes[groups] = 1;
        visit(i+1, groups+1, coefficient);
    }

    static int gcd(int a, int b) {
        return b == 0 ? a : gcd(b, a%b);
    }

    static long power(long x, int e) {
        long v = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) v = v*x%MOD;
            x = x*x%MOD;
        }
        return v;
    }

    static long solve(int n) {
        patterns.clear();
        visit(0, 0, 1);
        var freq = new java.util.HashMap<Integer,Integer>();
        boolean[] composite = new boolean[n+1];
        for (int p = 2; p <= n; ++p) {
            if (composite[p]) continue;
            if (p <= n/p)
                for (int i = p*p; i <= n; i += p) composite[i] = true;
            int e = 0;
            for (int x = n/p; x > 0; x /= p) e += x;
            freq.merge(e, 1, Integer::sum);
        }
        long[] inverse = new long[11];
        for (int i = 1; i <= 10; ++i) inverse[i] = power(i, MOD-2);
        long total = 0;
        for (var entry : patterns.entrySet()) {
            char[] key = entry.getKey().toCharArray();
            long ways = entry.getValue();
            int period = 1;
            for (int w : key) period = period/gcd(period, w)*w;
            int length = period*key.length;
            long[] dp = new long[length];
            dp[0] = 1;
            for (int w : key)
                for (int i = w; i < length; ++i) dp[i] = (dp[i]+dp[i-w])%MOD;
            // Forward differences within each residue class.
            for (int start = period; start < length; start += period)
                for (int i = length-1; i >= start; --i)
                    dp[i] = (dp[i]+MOD-dp[i-period])%MOD;
            for (var item : freq.entrySet()) {
                int e = item.getKey(), count = item.getValue();
                int t = e/period;
                long value = 0, choose = 1;
                for (int i = e%period, j = 0; i < length && j <= t; i += period, ++j) {
                    value = (value+choose*dp[i])%MOD;
                    choose = choose*(t-j)%MOD*inverse[j+1]%MOD;
                }
                ways = ways*power(value, count)%MOD;
            }
            total = (total+ways+MOD)%MOD;
        }
        return total*power(2*6*24, MOD-2)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
