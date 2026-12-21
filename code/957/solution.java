class Solver {
    static long triangle(int t) {
        return t < 0 ? 0 : (t+1)*(t+2)/2;
    }

    static long ways(int t, int a, int b, int c) {
        return triangle(t)
            - triangle(t-a-1) - triangle(t-b-1) - triangle(t-c-1)
            + triangle(t-a-b-2) + triangle(t-b-c-2) + triangle(t-c-a-2)
            - triangle(t-a-b-c-3);
    }

    static long solve(int days) {
        int a = 1, b = 0;
        for (int i = 1; i < days; ++i) {
            int next = 2*b;
            b += a;
            a = next;
        }
        long lines = (long)(a+1)*(b+1)*(b+1) - (long)a*b*b;
        // Inclusion-exclusion modulo 2^64. The answer fits in 63 bits.
        long triples = 0;
        for (int mask = 0; mask < 8; ++mask) {
            int x = mask & 1, y = (mask >> 1) & 1, z = mask >> 2;
            for (int t = 0; t <= a+2*b-x-y-z; ++t) {
                long term = ways(t, a-x, b-y, b-z)
                       * ways(t, b-x, a-y, b-z)
                       * ways(t, b-x, b-y, a-z);
                if ((x+y+z) % 2 == 0) triples += term;
                else triples -= term;
            }
        }
        return 3*lines*lines - 2*triples;
    }

    public static void main(String[] args) {
        System.out.println(solve(16));
    }
}
