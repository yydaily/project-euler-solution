import java.util.ArrayList;
import java.util.List;

class Solver {
    static long count(List<Long> factors, int i, long m) {
        // Here 3 does not divide the coordinate sum. Count 0 < x < m with x = -m mod 3.
        if (i == factors.size()) return (m + 1) / 3;
        return count(factors, i + 1, m) - count(factors, i + 1, m / factors.get(i));
    }

    public static void main(String[] args) {
        long sum = (12017639147L + 3) / 2;
        long remaining = sum;
        List<Long> factors = new ArrayList<>();
        for (long p = 2; p * p <= remaining; p++) {
            if (remaining % p == 0) {
                factors.add(p);
                while (remaining % p == 0) remaining /= p;
            }
        }
        if (remaining > 1) factors.add(remaining);
        System.out.println(count(factors, 0, sum));
    }
}
