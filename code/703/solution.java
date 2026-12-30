class Solver {
    static int next(int x, int n) {
        int y = x >> (n-3);
        int bit = (y >> 2) & ((y >> 1) ^ y);
        return ((x << 1) & ((1 << n)-1)) | bit;
    }

    static long solve(int n) {
        final long mod = 1001001011;
        int size = 1 << n;
        byte[] degree = new byte[size];
        int[] off = new int[size], on = new int[size];
        for (int x = 0; x < size; ++x) {
            int top = x >> (n-2);
            degree[x] = (byte)((top == 1 || top == 2) ? 1 : ((x & 1) == 0 ? 2 : 0));
            off[x] = on[x] = 1;
        }
        for (int start = 0; start < size; ++start) {
            int x = start;
            while (degree[x] == 0) {
                degree[x] = 3;  // processed, not a possible indegree
                int y = next(x, n);
                off[y] = (int)((long)off[y]*(off[x]+on[x]) % mod);
                on[y] = (int)((long)on[y]*off[x] % mod);
                --degree[y];
                x = y;
            }
        }

        // On a cycle the first and last boundary bits must agree.
        long result = 1;
        for (int start = 0; start < size; ++start) {
            if (degree[start] != 1) continue;
            long a = 1, b = 0, c = 0, d = 1;
            for (int x = start; degree[x] == 1; x = next(x, n)) {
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
