import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        final int rings = 100_000, limit = 12 * rings + 5;
        boolean[] prime = new boolean[limit + 1];
        Arrays.fill(prime, 2, prime.length, true);
        for (int p = 2; p * p <= limit; p++)
            if (prime[p])
                for (int n = p * p; n <= limit; n += p)
                    prime[n] = false;

        int count = 2; // Tiles 1 and 2
        for (int r = 2; r <= rings; r++) {
            int x = 6 * r;
            if (!prime[x - 1])
                continue;
            if (prime[x + 1] && prime[2 * x + 5] && ++count == 2000) {
                System.out.println(3L * r * (r - 1) + 2);
                return;
            }
            if (prime[x + 5] && prime[2 * x - 7] && ++count == 2000) {
                System.out.println(3L * r * (r + 1) + 1);
                return;
            }
        }
        throw new IllegalStateException("Increase the ring limit");
    }
}
