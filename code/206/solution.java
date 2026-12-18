import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

class Solver {
    static boolean matches(long square) {
        for (int digit = 9; digit >= 1; digit--, square /= 100) {
            if (square % 10 != digit) return false;
        }
        return true;
    }

    public static void main(String[] args) {
        // After removing two trailing zeros, the square ends in 9.
        List<Long> roots = Arrays.asList(3L, 7L);
        long place = 10;
        for (int digit : new int[]{8, 7, 6}) {
            List<Long> candidates = new ArrayList<>();
            for (long suffix : roots) {
                for (int pair = 0; pair < 100; pair++) {
                    long root = pair * place + suffix;
                    if (root * root / (10 * place) % 10 == digit) candidates.add(root);
                }
            }
            roots = candidates;
            place *= 100;
        }

        // The reduced square lies between 10^16 and 1.93 * 10^16.
        for (int prefix = 10; prefix <= 13; prefix++) {
            for (long suffix : roots) {
                long root = prefix * place + suffix;
                if (matches(root * root)) {
                    System.out.println(10 * root);
                    return;
                }
            }
        }
    }
}
