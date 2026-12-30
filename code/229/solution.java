class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int t = a % b;
            a = b;
            b = t;
        }
        return Math.abs(a);
    }

    static int squareCount(int root) {
        int[] matches = new int[root + 1];
        for (int k : new int[]{1, 2, 3, 7}) {
            // Reduced denominators of rational points on X^2 + kY^2 = 1.
            boolean[] seen = new boolean[root + 1];
            int bound = 2 * k * root;
            for (int v = 1; k * v * v <= bound; ++v) {
                int kvv = k * v * v;
                for (int u = 1; u * u + kvv <= bound; ++u) {
                    if (u * u == kvv || gcd(u, v) != 1) continue;
                    int den = u * u + kvv;
                    int step = den / gcd(den, gcd(u * u - kvv, 2 * u * v));
                    if (step <= root && !seen[step]) {
                        for (int i = step; i <= root; i += step) seen[i] = true;
                    }
                }
            }
            for (int i = 1; i <= root; ++i) {
                if (seen[i]) ++matches[i];
            }
        }
        int count = 0;
        for (int m : matches) {
            if (m == 4) ++count;
        }
        return count;
    }

    static int solve(int limit) {
        int root = (int) Math.sqrt(limit);
        int total = squareCount(root);
        boolean[] composite = new boolean[root + 1];
        int[] residues = {1, 25, 121};
        for (int r : residues) {
            if (r > limit) continue;
            boolean[] skip = new boolean[(limit - r) / 168 + 1];
            skip[0] = r == 1;
            for (int p = 2; p <= root; ++p) {
                if (composite[p]) continue;
                for (int i = p * p; i <= root; i += p) composite[i] = true;
                if (168 % p == 0) continue;
                int t = p % 168;
                long step = t == 1 || t == 25 || t == 121 ? p * p : p;
                // Find the first multiple in the current residue class.
                long first = step;
                while (first % 168 != r) first += step;
                for (long i = first / 168; i < skip.length; i += step) skip[(int) i] = true;
            }
            // Count entire intervals where floor(sqrt(limit / d)) equals t.
            int end = skip.length;
            for (int t = 1; end > 0; ++t) {
                int cutoff = limit / (t + 1) / (t + 1);
                int start = (cutoff + 168 - r) / 168;
                int count = 0;
                for (int i = start; i < end; ++i) {
                    if (!skip[i]) ++count;
                }
                total += t * count;
                end = start;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2_000_000_000));
    }
}
