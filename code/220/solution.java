class Solver {
    public static void main(String[] args) {
        long steps = 1_000_000_000_000L, size = 1;
        long u = 0, v = 1;
        while (size < steps) {
            long next = u + v;
            v -= u;
            u = next;
            size *= 2;
        }

        long x = 0, y = 0;
        while (steps < size) {
            // Endpoint of the first half, in the current orientation.
            long a = (u - v) / 2, b = (u + v) / 2;
            if (steps > size / 2) {
                // Walk backward from the endpoint and rotate the shorter curve left.
                x += u;
                y += v;
                steps = size - steps;
                u = -b;
                v = a;
            } else {
                u = a;
                v = b;
            }
            size /= 2;
        }
        System.out.println((x + u) + "," + (y + v));
    }
}
