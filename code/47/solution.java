class Solver {
    static int firstRun(int target) {
        for (int limit = 1024; ; limit *= 2) {
            byte[] counts = new byte[limit];
            int streak = 0;
            for (int n = 2; n < limit; n++) {
                // Only primes are still unmarked. Count each prime once per multiple.
                if (counts[n] == 0) {
                    for (int multiple = n; multiple < limit; multiple += n) {
                        counts[multiple]++;
                    }
                }

                streak = counts[n] == target ? streak + 1 : 0;
                if (streak == target) {
                    return n - target + 1;
                }
            }
        }
    }

    public static void main(String[] args) {
        System.out.println(firstRun(4));
    }
}
