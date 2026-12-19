class Solver {
    record Path(int u, int v, long ways) {}

    static double cost(long n, int a, int b) {
        var paths = new java.util.ArrayList<Path>();
        paths.add(new Path(0, 0, 1));
        int i = 0, j = 0;
        long capacity = 1;
        while (capacity < n) {
            Path left = paths.get(i), right = paths.get(j);
            long p = left.u + 1 - right.u, q = right.v + 1 - left.v;
            long x = p * Math.abs(p) * a, y = q * Math.abs(q) * b;
            if (x <= y) {
                ++i;
                long ways = left.ways;
                if (x == y) {
                    ++j;
                    ways += right.ways;
                }
                paths.add(new Path(left.u + 1, left.v, ways));
                capacity += ways;
            } else {
                ++j;
                paths.add(new Path(right.u, right.v + 1, right.ways));
                capacity += right.ways;
            }
        }
        Path last = paths.get(paths.size() - 1);
        return last.u * Math.sqrt(a) + last.v * Math.sqrt(b);
    }

    public static void main(String[] args) {
        double answer = 0;
        int f = 1, g = 1;
        for (int k = 1; k <= 30; ++k) {
            answer += cost(1000000000000L, k, f);
            int next = f + g;
            f = g;
            g = next;
        }
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", answer);
    }
}
