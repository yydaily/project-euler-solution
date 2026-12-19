class Solver {
    static long triples(long n) {
        long total = 0;
        for (long x = 1; 3*x*x <= n; x += 2) {
            long remaining = n-x*x;
            long z = (long)Math.sqrt(remaining-x*x) | 1;
            for (long y = x; y <= z; y += 2) {
                long target = remaining-y*y;
                while (z >= y && z*z > target) z -= 2;
                if (z < y) break;
                if (z*z == target)
                    total += x == z ? 1 : (x == y || y == z ? 3 : 6);
            }
        }
        return total;
    }

    static long solve(long n) {
        long m = 8*n+3;
        int k = 0;
        while (m%9 == 0) {
            m /= 9;
            ++k;
        }
        long count = triples(m);
        // Lift solutions with at least one coordinate prime to 3.
        long primitive = count * (m%3 == 0 ? 3 : (m%3 == 1 ? 4 : 2));
        for (int i = 0; i < k; ++i) {
            count += primitive;
            primitive *= 3;
        }
        return count;
    }

    public static void main(String[] args) {
        System.out.println(solve(17526000000000L));
    }
}
