import java.math.BigInteger;
import java.math.BigDecimal;
import java.math.MathContext;
import java.util.ArrayList;

class Solver {
    static ArrayList<Integer> lengths(long n, int base, int step) {
        ArrayList<Integer> result = new ArrayList<>();
        for (; n > 0; n /= base) {
            int count = 0;
            for (long x = n; x > 0; x /= step) count++;
            result.add(count);
        }
        return result;
    }

    static BigInteger count(long n) {
        var rows = lengths(n, 2, 3);
        var cols = lengths(n, 3, 2);
        BigInteger hooks = BigInteger.ONE, factorial = BigInteger.ONE;
        int cells = 0;
        for (int i = 0; i < rows.size(); i++) {
            for (int j = 0; j < rows.get(i); j++) {
                int hook = rows.get(i)-j+cols.get(j)-i-1;
                hooks = hooks.multiply(BigInteger.valueOf(hook));
                factorial = factorial.multiply(BigInteger.valueOf(++cells));
            }
        }
        return factorial.divide(hooks);
    }

    public static void main(String[] args) {
        var value = count(1000000000000000000L);
        System.out.println(new BigDecimal(value, new MathContext(11))
                           .toString().replace("E+", "e"));
    }
}
