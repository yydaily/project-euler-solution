class Solver {
    static final java.util.Map<Integer, Long> cache = new java.util.HashMap<>();

    static long divisors(int n) {
        if (cache.containsKey(n)) return cache.get(n);
        int root = (int)Math.sqrt(n);
        long total = -(long)root * root;
        for (int i = 1; i <= root; ++i) total += 2L * (n / i);
        cache.put(n, total);
        return total;
    }

    static long count(int r, int x) {
        int limit = (int)Math.sqrt(Math.min(r, x));
        int[] mu = new int[limit + 1];
        java.util.Arrays.fill(mu, 1);
        boolean[] composite = new boolean[limit + 1];
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            for (int i = p; i <= limit; i += p) {
                composite[i] = true;
                mu[i] *= -1;
            }
            for (int i = p * p; i <= limit; i += p * p) mu[i] = 0;
        }

        long total = 0;
        for (int s = 1; s <= limit; ++s) {
            if (mu[s] == 0) continue;
            int a = r / (s * s), b = x / (s * s);
            long previous = 0, previousOdd = 0;
            for (int left = 1; left <= Math.min(a, b); ) {
                int u = a / left, v = b / left;
                int end = Math.min(a / u, b / v);
                long full = divisors(end);
                long odd = s % 2 == 0 ? 0 : full - 2 * divisors(end / 2) + divisors(end / 4);
                long pairs = (long)u * v;
                total += mu[s] * ((full - previous) * (pairs + pairs % 2)
                                + (odd - previousOdd) * (pairs - pairs % 2));
                previous = full;
                previousOdd = odd;
                left = end + 1;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(2 * count(100000000, 1000000000));
    }
}
