import java.util.Arrays;

class Solver {
    static int firstRun(int target) {
        byte[] counts = new byte[2];
        int streak = 0;
        for (int low = 2; ; low *= 2) {
            int high = 2 * low;
            counts = Arrays.copyOf(counts, high);
            // Every proper prime divisor in [low, high) is smaller than low.
            for (int p = 2; p < low; p++) {
                if (counts[p] != 0) {
                    continue;
                }
                int first = (low + p - 1) / p * p;
                for (int m = first; m < high; m += p) {
                    counts[m]++;
                }
            }
            for (int n = low; n < high; n++) {
                int factors = counts[n] == 0 ? 1 : counts[n]; // Keep primes marked by zero.
                streak = factors == target ? streak + 1 : 0;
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
