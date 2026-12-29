#include <iostream>
#include <numeric>
#include <set>
using namespace std;

bool hasDistinctNonzeroDigits(int a, int b, int product) {
    bool seen[10] = {};
    for (int n : {a, b, product}) {
        while (n > 0) {
            int digit = n % 10;
            if (digit == 0 || seen[digit])
                return false;
            seen[digit] = true;
            n /= 10;
        }
    }
    return true;
}

int main() {
    set<int> products;
    // A four-digit product leaves five digits for the factors: 1 + 4 or 2 + 3.
    for (int a = 2; a <= 99; ++a) {
        if ((a + 1) % 3 == 0)
            continue;
        int firstB = a < 10 ? 1000 : 100;
        // The digit sum is 45, so (a + 1)(b + 1) is 1 modulo 9.
        while ((a + 1) * (firstB + 1) % 9 != 1)
            ++firstB;
        for (int b = firstB; a * b <= 9999; b += 9) {
            int product = a * b;
            if (hasDistinctNonzeroDigits(a, b, product))
                products.insert(product);
        }
    }
    cout << reduce(products.begin(), products.end(), 0) << '\n';
    return 0;
}
