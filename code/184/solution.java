class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    public static void main(String[] args) {
        final int radius = 105, limit = radius * radius - 1;
        // The vertical line contributes radius - 1 points on each ray.
        long singles = radius - 1, pairs = 0, triples = 0;
        for (int x = 1; x < radius; ++x) {
            for (int y = 1 - radius; y < radius; ++y) {
                int norm = x * x + y * y;
                if (norm > limit || gcd(x, Math.abs(y)) != 1) continue;
                int weight = (int) Math.sqrt(limit / norm);
                triples += weight * pairs;
                pairs += weight * singles;
                singles += weight;
            }
        }
        // Exactly two choices of ray signs surround the origin.
        System.out.println(2 * triples);
    }
}
