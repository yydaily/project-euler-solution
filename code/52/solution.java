import java.util.Arrays;

class Solver {
    static int[] digitCounts(int n) {
        int[] counts = new int[10];
        while (n > 0) {
            counts[n % 10]++;
            n /= 10;
        }
        return counts;
    }

    static boolean hasPermutedMultiples(int x) {
        int[] counts = digitCounts(x);
        for (int k = 2; k <= 6; k++) {
            if (!Arrays.equals(counts, digitCounts(k * x))) {
                return false;
            }
        }
        return true;
    }

    public static void main(String[] args) {
        for (int lower = 1; ; lower *= 10) {
            // 6x must have as many digits as x.
            int upper = (10 * lower - 1) / 6;
            // x and 2x agree modulo 9, so 9 divides x. Each power of 10 is 1 mod 9.
            for (int x = lower + 8; x <= upper; x += 9) {
                if (hasPermutedMultiples(x)) {
                    System.out.println(x);
                    return;
                }
            }
        }
    }
}
