#include <iostream>
#include <vector>
int power(int x, int exponent, int mod) {
    long long value = 1, base = x;
    while (exponent != 0) {
        if (exponent % 2 != 0) value = value * base % mod;
        base = base * base % mod;
        exponent /= 2;
    }
    return (int)value;
}

struct Entry {
    long long value, slope;
};

Entry compose(const std::vector<Entry>& outer, Entry inner, int mod) {
    int width = outer.size(), r = inner.value % width;
    Entry f = outer[r];
    return {(f.value + (inner.value-r)*f.slope) % mod,
            inner.slope*f.slope % (mod/width)};
}

int residue(int a, int b, int c, int d, int mod) {
    // width divides mod, and width squared is a multiple of mod.
    int width = mod == 512 ? 32 : (mod == 1953125 ? 3125 : mod);
    int period = mod/width;
    std::vector<Entry> table(width), out(width), temp(width);
    for (int x = 0; x < width; ++x) {
        long long prev = c ? power(x,c-1,mod) : 0;
        long long p = c ? prev*x % mod : 1;
        table[x] = {p*(x+1) % mod, (p + c*prev % mod * (x+1)) % period};
    }
    for (int layer = 0; layer <= a; ++layer) {
        for (int x = 0; x < width; ++x) {
            Entry f = table[x];
            out[x] = {x*f.value % mod, (f.value + x*f.slope) % period};
        }
        int repeats = b + (layer == 0 ? 1 : 0);
        while (repeats != 0) {
            if (repeats % 2 != 0)
                for (Entry& f : out) f = compose(table, f, mod);
            repeats /= 2;
            if (repeats != 0) {
                for (int x = 0; x < width; ++x) temp[x] = compose(table, table[x], mod);
                table.swap(temp);
            }
        }
        table.swap(out);
    }
    return (int)compose(table, {d % mod, 1}, mod).value;
}

int solve() {
    int a = residue(12,345678,9012345,678,512);
    int b = residue(12,345678,9012345,678,1953125);
    while (b % 512 != a) b += 1953125;
    return (b+90) % 1000000000;
}

int main() {
    std::cout << solve() << '\n';
}
