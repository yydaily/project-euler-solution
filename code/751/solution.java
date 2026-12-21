import java.math.BigInteger;
class Solver {
    static String solve() {
        // BigInteger keeps both interval endpoints exact.
        BigInteger prefix = BigInteger.TWO, scale = BigInteger.ONE;
        BigInteger slope = scale, offset = BigInteger.ZERO;
        int a = 2, places = 0;
        while (places < 25) {
            slope = slope.multiply(BigInteger.valueOf(a));
            offset = offset.add(BigInteger.valueOf(1-a)).multiply(BigInteger.valueOf(a));
            int choice = 0;
            for (int k = a; k < 2 * a; ++k) {
                var base = BigInteger.TEN.pow(Integer.toString(k).length());
                var digit = BigInteger.valueOf(k);
                var den = scale.multiply(base);
                var value = prefix.multiply(base).add(digit);
                var low = slope.multiply(value).add(offset.subtract(digit).multiply(den));
                if (low.compareTo(den) < 0 && low.add(slope).signum() > 0) {
                    if (choice != 0) throw new IllegalStateException("Ambiguous prefix");
                    choice = k;
                }
            }
            if (choice == 0) throw new IllegalStateException("No prefix");
            a = choice;
            for (int k = a; k > 0; k /= 10) {
                prefix = prefix.multiply(BigInteger.TEN);
                scale = scale.multiply(BigInteger.TEN);
                ++places;
            }
            prefix = prefix.add(BigInteger.valueOf(a));
        }
        var unit = BigInteger.TEN.pow(places - 24);
        var s = prefix.add(unit.shiftRight(1)).divide(unit).toString();
        return s.substring(0, 1) + "." + s.substring(1);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
