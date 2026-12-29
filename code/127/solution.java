import java.util.ArrayList;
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

        ArrayList<Integer> candidates = new ArrayList<>();
        for (int x = 1; x < limit; x++)
            if (2L * rad[x] * (rad[x] + 1) < limit)
                candidates.add(x);
        candidates.sort(Comparator.comparingInt(x -> rad[x]));
        long total = 0;
        for (int c = 3; c < limit; c++) {
            int bound = c / rad[c];
            if (bound <= 2)
                continue;
            for (int x : candidates) {
                // Choose x by its smaller radical, not its numerical value.
                int r = rad[x];
                if (r * (r + 1) >= bound)
                    break;
                if (x >= c)
                    continue;
                int s = rad[c - x];
                if (r < s && (long) r * s < bound && gcd(x, c) == 1)
                    total += c;
            }
        }
        System.out.println(total);
    }
}
