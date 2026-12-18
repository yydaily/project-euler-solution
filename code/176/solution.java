import java.util.ArrayList;
import java.util.List;

class Solver {
    public static void main(String[] args) {
        // Each factor 2e + 1 of the divisor count determines one exponent.
        int remaining = 2 * 47547 + 1;
        List<Integer> exponents = new ArrayList<>();
        for (int factor = 3; factor <= remaining; factor += 2) {
            while (remaining % factor == 0) {
                exponents.add((factor - 1) / 2);
                remaining /= factor;
            }
        }

        // Assign the largest exponent to the smallest prime. The leg is twice the base.
        long leg = 2;
        for (int prime : new int[]{2, 3, 5, 7, 11}) {
            int power = exponents.remove(exponents.size() - 1);
            for (int i = 0; i < power; ++i) leg *= prime;
        }
        System.out.println(leg);
    }
}
