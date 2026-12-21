class Solver {
    static final long mod = 1000000007;

    static long power(long x, int e) {
        long result = 1;
        while (e > 0) {
            if (e % 2 == 1) result = result*x % mod;
            x = x*x % mod;
            e /= 2;
        }
        return result;
    }

    static long solve(int n) {
        boolean[] composite = new boolean[n+1];
        int[] exps = new int[2*(int)Math.sqrt(n)+2];
        int[] counts = new int[exps.length];
        int size = 0;
        for (int p = 2; p <= n; ++p) {
            if (composite[p]) continue;
            if (p <= n/p)
                for (int j = p*p; j <= n; j += p) composite[j] = true;
            int e = 0;
            for (int x = n/p; x > 0; x /= p) e += x;
            if (size == 0 || exps[size-1] != e) {
                exps[size++] = e;
            }
            ++counts[size-1];
        }

        long total = 0;
        for (int start = 1; start <= exps[0]; ) {
            int end = exps[0];
            long ways = 1;
            for (int i = 0; i < size && exps[i] >= start; ++i) {
                int q = exps[i] / start;
                end = Math.min(end, exps[i] / q);
                ways = ways * power(q+1, counts[i]) % mod;
            }
            total = (total + (end-start+1)*(ways-1)) % mod;
            start = end + 1;
        }
        return (total + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
