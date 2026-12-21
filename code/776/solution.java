import java.math.BigInteger;
import java.math.BigDecimal;
import java.math.RoundingMode;
import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        String digits = "1234567890123456789";
        long[] count = {0};
        BigInteger[] value = {BigInteger.ZERO};
        long prefix = 0;
        int sum = 0;
        for (char ch : digits.toCharArray()) {
            int limit = ch-'0';
            long[] c = new long[count.length+9];
            BigInteger[] v = new BigInteger[c.length];
            Arrays.fill(v, BigInteger.ZERO);
            for (int s = 0; s < count.length; ++s) {
                BigInteger base = value[s].multiply(BigInteger.TEN);
                for (int d = 0; d <= 9; ++d) {
                    c[s+d] += count[s];
                    v[s+d] = v[s+d].add(base).add(BigInteger.valueOf(d*count[s]));
                }
            }
            for (int d = 0; d < limit; ++d) {
                ++c[sum+d];
                v[sum+d] = v[sum+d].add(BigInteger.valueOf(10*prefix+d));
            }
            prefix = 10*prefix+limit;
            sum += limit;
            count = c;
            value = v;
        }
        value[sum] = value[sum].add(BigInteger.valueOf(prefix));
        BigDecimal result = BigDecimal.ZERO;
        for (int s = 1; s < value.length; ++s)
            result = result.add(new BigDecimal(value[s]).divide(BigDecimal.valueOf(s), 25, RoundingMode.HALF_UP));
        int exp = result.precision()-result.scale()-1;
        System.out.println(result.movePointLeft(exp).setScale(12, RoundingMode.HALF_UP) + "e" + exp);
    }
}
