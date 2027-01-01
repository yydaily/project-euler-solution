class Solver {
    static int power(int x, int exponent, int mod) {
        long value = 1, base = x;
        while (exponent != 0) {
            if (exponent % 2 != 0) value = value * base % mod;
            base = base * base % mod;
            exponent /= 2;
        }
        return (int)value;
    }

    static class Table {
        final long[] value, slope;

        Table(int width) {
            value = new long[width];
            slope = new long[width];
        }
    }

    static void compose(Table outer, Table inner, Table result, int mod) {
        int width = outer.value.length;
        for (int x = 0; x < width; ++x) {
            long value = inner.value[x], slope = inner.slope[x];
            int r = (int)(value % width);
            result.value[x] = (outer.value[r] + (value-r)*outer.slope[r]) % mod;
            result.slope[x] = slope*outer.slope[r] % (mod/width);
        }
    }

    static int residue(int a, int b, int c, int d, int mod) {
        // width divides mod, and width squared is a multiple of mod.
        int width = mod == 512 ? 32 : (mod == 1953125 ? 3125 : mod);
        int period = mod/width;
        Table table = new Table(width), out = new Table(width), temp = new Table(width);
        for (int x = 0; x < width; ++x) {
            long prev = c > 0 ? power(x,c-1,mod) : 0;
            long p = c > 0 ? prev*x % mod : 1;
            table.value[x] = p*(x+1) % mod;
            table.slope[x] = (p + c*prev % mod * (x+1)) % period;
        }
        for (int layer = 0; layer <= a; ++layer) {
            for (int x = 0; x < width; ++x) {
                out.value[x] = x*table.value[x] % mod;
                out.slope[x] = (table.value[x] + x*table.slope[x]) % period;
            }
            int repeats = b + (layer == 0 ? 1 : 0);
            while (repeats != 0) {
                if (repeats % 2 != 0) compose(table, out, out, mod);
                repeats /= 2;
                if (repeats != 0) {
                    compose(table, table, temp, mod);
                    Table swap = table;
                    table = temp;
                    temp = swap;
                }
            }
            Table swap = table;
            table = out;
            out = swap;
        }
        int x = d % mod, r = x % width;
        return (int)((table.value[r] + (x-r)*table.slope[r]) % mod);
    }

    static int solve() {
        int a = residue(12,345678,9012345,678,512);
        int b = residue(12,345678,9012345,678,1953125);
        while (b % 512 != a) b += 1953125;
        return (b+90) % 1000000000;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
