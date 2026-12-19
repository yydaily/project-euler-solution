class Solver {
    static final long MOD = 987654321;

    static long power(long x, long k) {
        long value = 1;
        x = (x+MOD)%MOD;
        for (; k > 0; k >>= 1) {
            if ((k&1) != 0) value = value*x%MOD;
            x = x*x%MOD;
        }
        return value;
    }

    static long solve(int n, long k) {
        byte[] omega = new byte[n+1];
        for (int p = 2; p <= n; p++) {
            if (omega[p] != 0) continue;
            for (long q = p; q <= n; q *= p)
                for (int j = (int)q; j <= n; j += (int)q) ++omega[j];
        }

        int[] sg = new int[24];
        for (int t = 1; t <= 23; t++) {
            boolean[] seen = new boolean[64];
            for (int a = 1; a < t; a++)
                for (int b = 1; b < t; b++) seen[sg[a]^sg[b]] = true;
            while (seen[sg[t]]) ++sg[t];
        }
        long[] count = new long[64];
        for (int i = 2; i <= n; ++i) ++count[sg[omega[i]]];
        for (int step = 1; step < 64; step *= 2) {
            for (int i = 0; i < 64; i += 2*step) {
                for (int j = i; j < i+step; j++) {
                    long a = count[j], b = count[j+step];
                    count[j] = a+b;
                    count[j+step] = a-b;
                }
            }
        }
        // The zero XOR coefficient is the average of all transformed powers.
        long losing = 0;
        for (long x : count) losing = (losing+power(x,k))%MOD;
        for (int j = 0; j < 6; ++j) losing = (losing+losing%2*MOD)/2;
        return (power(n-1,k)+MOD-losing)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000, 1000000000000L));
    }
}
