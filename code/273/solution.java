class Solver {
    static int[] xs = new int[16];
    static int[] ys = new int[16];
    static int size = 0;

    static long visit(int start, long a, long b) {
        long total = Math.min(Math.abs(a), Math.abs(b));
        for (int i = start; i < size; ++i) {
            long x = xs[i], y = ys[i];
            total += visit(i + 1, a*x - b*y, a*y + b*x);
            total += visit(i + 1, a*x + b*y, b*x - a*y);
        }
        return total;
    }

    public static void main(String[] args) {
        for (int p = 5; p < 150; p += 4) {
            boolean prime = true;
            for (int d = 2; d * d <= p; ++d)
                if (p % d == 0) prime = false;
            if (!prime) continue;
            for (int x = 1; x * x < p; ++x) {
                int y = (int) Math.sqrt(p - x * x);
                if (x * x + y * y == p) {
                    xs[size] = x;
                    ys[size++] = y;
                    break;
                }
            }
        }

        // Fix the first factor to remove conjugate duplicates.
        long total = 0;
        for (int i = 0; i < size; ++i) total += visit(i + 1, xs[i], ys[i]);
        System.out.println(total);
    }
}
