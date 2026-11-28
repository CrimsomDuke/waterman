import 'bootstrap/dist/css/bootstrap.min.css';
import 'bootstrap-icons/font/bootstrap-icons.css';
import * as bootstrap from 'bootstrap';
import Alpine from 'alpinejs';
import './style.css';
import { watermanPublic } from './store.js';

window.bootstrap = bootstrap;
window.Alpine = Alpine;

// Register the page store before starting Alpine
Alpine.data('watermanPublic', watermanPublic);

Alpine.start();
