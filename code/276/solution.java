class Solver {
    static long[] ways = new long[48];
    static java.util.Map<Integer, Long> memo = new java.util.HashMap<>();

    static long triangles(int n) {
        if (n < 3) return 0;
        int r = (n - 3) % 12;
        long q = (n - 3) / 12;
        // Each residue class is a cubic. Interpolate by forward differences.
        long a = ways[r], b = ways[r + 12], c = ways[r + 24], d = ways[r + 36];
        long choose2 = q * (q - 1) / 2;
        long choose3 = q * (q - 1) * (q - 2) / 6;
        return a + (b-a)*q + (c-2*b+a)*choose2 + (d-3*c+3*b-a)*choose3;
    }

    static long primitive(int n) {
        if (memo.containsKey(n)) return memo.get(n);
        long total = triangles(n);
        for (int left = 2; left <= n / 3; ) {
            int q = n / left, right = n / q;
            total -= (right - left + 1) * primitive(q);
            left = right + 1;
        }
        memo.put(n, total);
        return total;
    }

    public static void main(String[] args) {
        ways[0] = 1;
        for (int step = 1; step <= 4; ++step) {
            for (int i = step; i < 48; ++i) ways[i] += ways[i - step];
        }
        System.out.println(primitive(10000000));
    }
}
