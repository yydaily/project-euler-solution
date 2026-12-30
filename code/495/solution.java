class Solver {
    static final int MOD = 1000000007;
    static int[][] rows;
    static int[] exponents, inv;

    static long partitions(int left, int minimum, int repeat, int depth) {
        if (left == 0) {
            long value = 1;
            for (int e : exponents) value = value*rows[depth][e]%MOD;
            return value;
        }
        long total = 0;
        for (int len = minimum; len <= left; len++) {
            if (depth == 0 && len > exponents[exponents.length-1]) break;
            if (len < left && left < 2*len) continue;
            int copies = len == minimum ? repeat+1 : 1;
            if (len == left) {
                // Only the requested coefficients are read at a leaf.
                for (int e : exponents) {
                    long acc = 0;
                    for (int j = e; j >= 0; j -= len) acc += rows[depth][j];
                    rows[depth+1][e] = (int)(acc%MOD);
                }
            } else {
                // Append a factor 1/(1-x^len) to the generating function.
                for (int e = 0; e <= exponents[0]; e++) {
                    int v = rows[depth][e];
                    if (e >= len) v += rows[depth+1][e-len];
                    rows[depth+1][e] = v >= MOD ? v-MOD : v;
                }
            }
            long value = partitions(left-len, len, copies, depth+1);
            value = value*inv[len]%MOD*inv[copies]%MOD;
            total += len%2 == 1 ? value : -value;
        }
        return (total%MOD+MOD)%MOD;
    }

    static long solve(int n, int k) {
        boolean[] composite = new boolean[n+1];
        exponents = new int[n];
        int count = 0;
        for (int p = 2; p <= n; p++) {
            if (composite[p]) continue;
            for (int j = p*p; j <= n; j += p) composite[j] = true;
            int e = 0;
            for (int q = n/p; q > 0; q /= p) e += q;
            exponents[count++] = e;
        }
        exponents = java.util.Arrays.copyOf(exponents, count);
        inv = new int[k+1];
        inv[1] = 1;
        for (int i = 2; i <= k; i++)
            inv[i] = (int)(MOD-(long)(MOD/i)*inv[MOD%i]%MOD);
        rows = new int[k+1][exponents[0]+1];
        rows[0][0] = 1;
        return partitions(k, 1, 0, 0);
    }

    public static void main(String[] args) {
        System.out.println(solve(10000, 30));
    }
}
