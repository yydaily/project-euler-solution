import java.util.ArrayList;
import java.util.List;

class Solver {
    static int digitSum(long n) {
        int sum = 0;
        while (n > 0) {
            sum += (int) (n % 10);
            n /= 10;
        }
        return sum;
    }

    public static void main(String[] args) {
        final long limit = 999_999_999_999_999_999L;
        final int rank = 30;
        List<Long> terms = new ArrayList<>();
        for (long base = 2; base <= 9 * 18; base++) {
            long power = base;
            while (power <= limit / base) {
                power *= base;
                if (power >= 10 && digitSum(power) == base)
                    terms.add(power);
            }
        }
        // All omitted values exceed the limit, so the first 30 terms are final.
        if (terms.size() < rank)
            throw new IllegalStateException("Insufficient search range");
        terms.sort(null);
        System.out.println(terms.get(rank - 1));
    }
}
