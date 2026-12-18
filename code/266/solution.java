import java.math.BigInteger;
import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        BigInteger[][] halves = new BigInteger[2][1 << 21];
        halves[0][0] = halves[1][0] = BigInteger.ONE;
        int[] sizes = {1, 1};
        int side = 0;
        BigInteger product = BigInteger.ONE;
        for (int p = 2; p < 190; ++p) {
            boolean prime = true;
            for (int q = 2; q * q <= p; ++q)
                if (p % q == 0) prime = false;
            if (!prime) continue;
            BigInteger factor = BigInteger.valueOf(p);
            product = product.multiply(factor);
            BigInteger[] values = halves[side];
            int n = sizes[side];
            for (int i = 0; i < n; ++i) values[n + i] = values[i].multiply(factor);
            sizes[side] *= 2;
            side ^= 1;
        }

        BigInteger bound = product.sqrt();
        BigInteger[] left = halves[0], right = halves[1];
        Arrays.sort(left);
        Arrays.sort(right);
        int j = right.length - 1;
        BigInteger best = BigInteger.ONE;
        for (BigInteger x : left) {
            if (x.compareTo(bound) > 0) break;
            BigInteger value = x.multiply(right[j]);
            while (value.compareTo(bound) > 0) value = x.multiply(right[--j]);
            best = best.max(value);
        }
        System.out.println(best.mod(BigInteger.TEN.pow(16)));
    }
}
