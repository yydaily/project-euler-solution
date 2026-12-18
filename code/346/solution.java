import java.util.HashSet;

class Solver {
    static long solve(long limit) {
        long last = ((long) Math.sqrt(4 * limit - 7) - 1) / 2;
        long total = 1 + last * (last + 1) * (last + 2) / 3 + last - 3;
        HashSet<Long> longer = new HashSet<>();
        for (long b = 2; ; ++b) {
            long x = ((b + 1) * b + 1) * b + 1;
            if (x >= limit) break;
            for (; x < limit; x = x * b + 1) {
                // A three-digit repunit has 4x-3 = (2b+1)^2.
                long r = (long) Math.sqrt(4 * x - 3);
                if (r * r != 4 * x - 3 && longer.add(x)) total += x;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
