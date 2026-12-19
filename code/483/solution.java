class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long t = a%b;
            a = b;
            b = t;
        }
        return a;
    }

    static double solve(int n) {
        int[] largest = new int[n+1];
        for (int p = 2; p <= n; p++)
            if (largest[p] == 0)
                for (int j = p; j <= n; j += p) largest[j] = p;

        var dp = new java.util.ArrayList<java.util.HashMap<Long, Double>>();
        for (int i = 0; i <= n; i++) dp.add(new java.util.HashMap<>());
        dp.get(0).put(1L, 1.0);
        for (int p = n; p >= 2; p--) {
            if (largest[p] != p) continue;
            for (int len = n/p*p; len >= p; len -= p) {
                if (largest[len] != p) continue;
                // Add all positive multiplicities of this cycle length.
                for (int used = n-len; used >= 0; used--) {
                    for (var e : dp.get(used).entrySet()) {
                        long order = e.getKey(); double w = e.getValue();
                        long next = order/gcd(order,len)*len;
                        for (int i = used+len; i <= n; i += len) {
                            w /= i-used;
                            dp.get(i).merge(next, w, Double::sum);
                        }
                    }
                }
            }
            // No subsequent length is divisible by p.
            for (int i = 0; i <= n; i++) {
                var reduced = new java.util.HashMap<Long, Double>();
                for (var e : dp.get(i).entrySet()) {
                    long order = e.getKey(); double w = e.getValue();
                    while (order%p == 0) {
                        order /= p;
                        w *= p*p;
                    }
                    reduced.merge(order, w, Double::sum);
                }
                dp.set(i, reduced);
            }
        }
        double value = 0;
        for (int i = 0; i <= n; i++)
            value = value/(n-i+1)+dp.get(i).getOrDefault(1L, 0.0);
        return value;
    }

    public static void main(String[] args) {
        System.out.println(String.format(java.util.Locale.ROOT, "%.9e", solve(350)).replace("e+", "e"));
    }
}
