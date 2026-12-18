class Solver {
    static final long SCALE = 1_000_000_000L;

    static long step(long value) {
        double x = (double) value / SCALE;
        return (long) Math.floor(Math.pow(2, 30.403243784 - x * x));
    }

    public static void main(String[] args) {
        // Store u_n in billionths, so equality of states is exact.
        long previous = -SCALE, current = step(previous);
        while (true) {
            long next = step(current);
            if (next == previous) break;
            previous = current;
            current = next;
        }
        long sum = previous + current;
        System.out.printf("%d.%09d%n", sum / SCALE, sum % SCALE);
    }
}
