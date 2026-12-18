class Solver {
    static final int LIMIT = 10000;

    static long solve() {
        // Reuse the queue and stamp each visited remainder with the current n.
        int[] seen = new int[LIMIT], queue = new int[LIMIT + 1];
        long[] quotient = new long[LIMIT + 1];
        long total = 0;
        for (int n = 1; n <= LIMIT; ++n) {
            int tail = 1;
            boolean found = false;
            for (int head = 0; head < tail && !found; ++head) {
                for (int d = head == 0 ? 1 : 0; d <= 2; ++d) {
                    int value = 10 * queue[head] + d;
                    int r = value % n;
                    long q = 10 * quotient[head] + value / n;
                    if (r == 0) {
                        total += q;
                        found = true;
                        break;
                    }
                    if (seen[r] != n) {
                        seen[r] = n;
                        queue[tail] = r;
                        quotient[tail++] = q;
                    }
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
