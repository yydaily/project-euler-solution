#include <iostream>
#include <vector>
#include <iomanip>
#include <array>
#include <climits>
#include <stdexcept>
#include <unordered_map>
#include <unordered_set>

const long long P = 2000000011;
const int LIMIT = 256;
int best = LIMIT+1, count = 0, length = 0;
std::unordered_map<long long,std::array<int,4>> small;
int primes[LIMIT], path[LIMIT], answer[LIMIT];
long long inv[LIMIT];

long long inverse(long long x) {
    long long y = 1;
    for (long long e = P-2; e > 0; e /= 2) {
        if (e%2 == 1) y = y*x%P;
        x = x*x%P;
    }
    return y;
}

void build() {
    long long x = 1;
    for (int a = 0; a <= LIMIT; ++a, x = x*2%P) {
        long long y = x;
        for (int b = 0; a+2*b <= LIMIT; ++b, y = y*3%P) {
            long long z = y;
            for (int c = 0; a+2*b+4*c <= LIMIT; ++c, z = z*5%P) {
                int cost = a+2*b+4*c;
                if (!small.count(z) || cost < small[z][0])
                    small[z] = {cost,a,b,c};
            }
        }
    }
}

void search(int start, int cost, long long need, int depth) {
    if (small.count(need)) {
        auto hit = small[need];
        if (cost+hit[0] < best) {
            best = cost+hit[0];
            length = 0;
            for (int i = 0; i < hit[1]; ++i) answer[length++] = 2;
            for (int i = 0; i < hit[2]; ++i) answer[length++] = 3;
            for (int i = 0; i < hit[3]; ++i) answer[length++] = 5;
            for (int i = 0; i < depth; ++i) answer[length++] = path[i];
        }
    }
    for (int i = start; i < count && cost+primes[i]-1 < best; ++i) {
        path[depth] = primes[i];
        search(i, cost+primes[i]-1, need*inv[i]%P, depth+1);
    }
}

unsigned long long solve() {
    build();
    for (int q = 7; q <= LIMIT+1; ++q) {
        int d = 2;
        while (d*d <= q && q%d != 0) ++d;
        if (d*d > q) {
            primes[count] = q;
            inv[count++] = inverse(q);
        }
    }
    search(0, 0, P-1, 0);
    std::unordered_set<long long> used;
    long long value = 1;
    unsigned long long product = 1;
    for (int i = 0; i < length; ++i) {
        long long x = inverse(value);
        value = value*answer[i]%P;
        if (!used.insert(x).second || !used.insert(value).second)
            throw std::logic_error("Repeated endpoint");
        if (product > ULLONG_MAX/answer[i]) throw std::overflow_error("Product too large");
        product *= answer[i];
    }
    if (value != P-1) throw std::logic_error("No certificate");
    return product;
}

int main() {
    std::cout << solve() << '\n';
}
