class Solver {
    static long solve(int n) {
        final long mod = 1001001011;
        int size = 1 << n;
        int[] edge = new int[size], degree = new int[size], queue = new int[size];
        long[] off = new long[size], on = new long[size];
        for (int x = 0; x < size; ++x) {
            int y = x >> (n-3);
            int bit = (y >> 2) & ((y >> 1) ^ y);
            edge[x] = ((x << 1) & (size-1)) | bit;
            ++degree[edge[x]];
            off[x] = on[x] = 1;
        }
        int tail = 0;
        for (int x = 0; x < size; ++x)
            if (degree[x] == 0) queue[tail++] = x;
        for (int i = 0; i < tail; ++i) {
            int x = queue[i], y = edge[x];
            off[y] = off[y]*(off[x]+on[x]) % mod;
            on[y] = on[y]*off[x] % mod;
            if (--degree[y] == 0) queue[tail++] = y;
        }

        // On a cycle the first and last boundary bits must agree.
        long result = 1;
        for (int start = 0; start < size; ++start) {
            if (degree[start] == 0) continue;
            long a = 1, b = 0, c = 0, d = 1;
            for (int x = start; degree[x] != 0; x = edge[x]) {
                degree[x] = 0;
                long newB = a*on[x] % mod, newD = c*on[x] % mod;
                a = (a+b)*off[x] % mod;
                c = (c+d)*off[x] % mod;
                b = newB;
                d = newD;
            }
            result = result*(a+d) % mod;
        }
        return result;
    }

    public static void main(String[] args) {
        System.out.println(solve(20));
    }
}
