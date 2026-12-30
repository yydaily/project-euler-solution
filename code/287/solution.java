class Solver {
    static long height(long square, long x) {
        return (long) Math.sqrt(square - x * x);
    }

    static long near(long h, long side, long radius) {
        return Math.min(radius / side, h / side + 1) + (h + side - 1) / side;
    }

    static long far(long h, long side) {
        return h / side + (h + 1) / side;
    }

    static long length(int n) {
        final long radius = 1L << (n - 1);
        final long square = radius * radius;
        final long diag = (long) Math.sqrt(square / 2);
        // Root plus the 2*radius - 1 mixed 2-by-2 blocks, when present.
        long splits = n >= 2 ? 2 * radius : 1;
        for (long side = 4; side <= radius; side *= 2) {
            // Count corner pairs with x <= diag. Multiples of side share one height.
            long low = 0;
            for (long x = 0; x <= diag; x += side) {
                long h = height(square, x);
                low += near(h, side, radius);
                if (x != 0) low -= far(h, side);
                if (x + 1 <= diag) low += near(height(square, x + 1), side, radius);
                if (x + side - 1 <= diag) low -= far(height(square, x + side - 1), side);
            }
            // Reflect across the diagonal and remove the doubly counted squares.
            long a = near(diag, side, radius), b = far(diag, side);
            splits += 2 * low - a * a + b * b;
        }
        return 7 * splits + 2;
    }

    public static void main(String[] args) {
        System.out.println(length(24));
    }
}
