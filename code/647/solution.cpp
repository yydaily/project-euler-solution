#include <iostream>
#include <algorithm>
using namespace std;

int main() {
    long long limit = 1000000000000LL;
    long long total = 0LL;
    long long sides = 3LL;
    while (true) {
        long long before = total;
        long long k = 1LL;
        long long factor = max(1LL, sides - 4);
        while (true) {
            long long root = 2 * (sides - 2) * k + 1;
            if (root > limit / root) {
                break;
            }
            long long other = (sides - 2) * k + 1;
            if (2 * limit / factor / factor / k < other) {
                break;
            }
            total += root * root + factor * factor * k * other / 2;
            k += 1;
        }
        if (total == before) {
            break;
        }
        sides += 2;
    }
    cout << total << "\n";
}
