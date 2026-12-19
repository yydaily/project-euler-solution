#include <iomanip>
#include <iostream>
using namespace std;

int main() {
    long double mean = 1, variance = 0;
    for (int d : {4, 6, 8, 12, 20}) {
        // Condition on the previous sum, which is the new number of dice.
        long double face = (d+1)/2.0L;
        variance = mean * (d*d-1)/12.0L + variance * face * face;
        mean *= face;
    }
    cout << fixed << setprecision(4) << variance << '\n';
}
