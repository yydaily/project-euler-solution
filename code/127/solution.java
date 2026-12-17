import java.util.Arrays;
import java.util.Comparator;

class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    public static void main(String[] args) {
        final int limit = 120_000;
        int[] rad = new int[limit];
        Arrays.fill(rad, 1);
        for (int p = 2; p < limit; p++) {
            if (rad[p] == 1)
                for (int n = p; n < limit; n += p)
                    rad[n] *= p;
        }

        Integer[] candidates = new Integer[limit / 2 - 1];
        Arrays.setAll(candidates, i -> i + 1);
        Arrays.sort(candidates, Comparator.comparingInt(a -> rad[a]));
        long total = 0;
        for (int c = 3; c < limit; c++) {
            int bound = c / rad[c];
            for (int a : candidates) {
                // b > a >= 1, so rad(b) is at least 2.
                if (2 * rad[a] >= bound)
                    break;
                if (2 * a < c && (long) rad[a] * rad[c - a] < bound && gcd(a, c) == 1)
                    total += c;
            }
        }
        System.out.println(total);
    }
}
